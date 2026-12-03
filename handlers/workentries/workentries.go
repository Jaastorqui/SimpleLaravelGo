package workentries

import (
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

const clockLayout = "15:04"

type filters struct {
	Day date.Date `json:"day"`
}

type entryForm struct {
	Day          date.Date `json:"day"`
	Start        string    `json:"start"`
	End          string    `json:"end"`
	BreakMinutes int       `json:"breakMinutes"`
	SickMinutes  int       `json:"sickMinutes"`
}

func (f *entryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Day, rule.Required, rule.Date),
		rule.Field(&f.Start, rule.DateFormat(clockLayout)),
		rule.Field(&f.End, rule.DateFormat(clockLayout)),
		rule.Field(&f.BreakMinutes, rule.Min(0), rule.Max(1439)),
		rule.Field(&f.SickMinutes, rule.Min(0), rule.Max(models.WorkdayMinutes)),
	)
}

type totals struct {
	Worked  int `json:"worked"`
	Sick    int `json:"sick"`
	Balance int `json:"balance"`
}

func (t *totals) add(e models.WorkEntry, holiday bool) {
	t.Worked += e.WorkedMinutes()
	t.Sick += e.SickMinutes
	t.Balance += e.BalanceMinutes(holiday)
}

type dayRow struct {
	Day     string            `json:"day"`
	Weekend bool              `json:"weekend"`
	Holiday string            `json:"holiday"`
	Entry   *models.WorkEntry `json:"entry"`
	Totals  totals            `json:"totals"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}

	today := date.Today(r)
	selected := query.Day
	if selected.IsZero() {
		selected = today
	}
	weekStart := selected.AddDays(-(int(selected.Weekday()) + 6) % 7)
	weekEnd := weekStart.AddDays(6)
	_, weekNumber := weekStart.In(time.UTC).ISOWeek()
	yearStart := date.Date{Year: selected.Year, Month: time.January, Day: 1}
	yearEnd := yearStart.AddYears(1).AddDays(-1)
	first, last := yearStart, yearEnd
	if weekStart.Before(first) {
		first = weekStart
	}
	if weekEnd.After(last) {
		last = weekEnd
	}

	holidays, err := models.LoadHolidayYears(r, first.Year, last.Year)
	if err != nil {
		return web.Fail(err)
	}
	for year := first.Year; year <= last.Year; year++ {
		if holidays[year] == nil {
			key := fmt.Sprintf("norwegian-holidays:sync:%d", year)
			queued, err := cache.Add(r, key, true, 5*time.Minute)
			if err != nil {
				return web.Fail(err)
			}
			if queued {
				if _, err := queue.Dispatch(r, jobs.SyncNorwegianHolidays{Year: year}); err != nil {
					_ = cache.Forget(r, key)
					return web.Fail(err)
				}
			}
		}
	}

	entries, err := model.Query[models.WorkEntry]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereBetween("worked_on", first, last).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var week, year totals
	byDay := make(map[date.Date]models.WorkEntry, len(entries))
	for _, entry := range entries {
		byDay[entry.WorkedOn] = entry
		if entry.WorkedOn.Year == selected.Year {
			year.add(entry, holidays.Name(entry.WorkedOn) != "")
		}
	}
	days := make([]dayRow, 7)
	for i := range days {
		day := weekStart.AddDays(i)
		holiday := holidays.Name(day)
		if holiday == "" && day.Weekday() == time.Sunday {
			holiday = "Sunday"
		}
		row := dayRow{Day: day.String(), Weekend: i >= 5, Holiday: holiday}
		if entry, ok := byDay[day]; ok {
			row.Entry = &entry
			row.Totals.add(entry, holiday != "")
			week.add(entry, holiday != "")
		}
		days[i] = row
	}

	return inertia.Render("WorkHours", inertia.Props{
		"today":       today.String(),
		"selected":    selected.String(),
		"previous":    selected.AddDays(-7).String(),
		"next":        selected.AddDays(7).String(),
		"weekNumber":  weekNumber,
		"year":        selected.Year,
		"days":        days,
		"weekTotals":  week,
		"yearTotals":  year,
		"weekReady":   holidays[weekStart.Year] != nil && holidays[weekEnd.Year] != nil,
		"yearReady":   holidays[selected.Year] != nil,
		"dailyTarget": models.WorkdayMinutes,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[entryForm]()
	if err != nil {
		return web.Fail(err)
	}
	entry := models.WorkEntry{
		UserID:      models.CurrentUser(r).ID,
		WorkedOn:    form.Day,
		SickMinutes: form.SickMinutes,
	}
	if form.SickMinutes > 0 {
		holidays, err := models.LoadHolidayYears(r, form.Day.Year, form.Day.Year)
		if err != nil {
			return web.Fail(err)
		}
		if models.WorkTarget(form.Day, holidays.Name(form.Day) != "") == 0 {
			return web.Invalid("sickMinutes", "Sick leave can only be logged on a scheduled workday.")
		}
	}
	hasShift := form.Start != "" || form.End != ""
	switch {
	case !hasShift && form.SickMinutes == 0:
		return web.Invalid("start", "Enter work times or add sick leave.")
	case hasShift && form.SickMinutes == models.WorkdayMinutes:
		return web.Invalid("sickMinutes", "Choose partial sick leave to record work on the same day.")
	case hasShift:
		if form.Start == "" || form.End == "" {
			return web.Invalid("end", "Enter both start and end times.")
		}
		start, _ := time.Parse(clockLayout, form.Start)
		end, _ := time.Parse(clockLayout, form.End)
		entry.StartMinute = start.Hour()*60 + start.Minute()
		entry.EndMinute = end.Hour()*60 + end.Minute()
		entry.BreakMinutes = form.BreakMinutes
		if entry.ShiftMinutes() == 0 {
			return web.Invalid("end", "Start and end times must be different.")
		}
		if entry.WorkedMinutes() <= 0 {
			return web.Invalid("breakMinutes", "The break must be shorter than the shift.")
		}
	}

	if _, err := model.Upsert(r, []models.WorkEntry{entry}, []string{"user_id", "worked_on"},
		"start_minute", "end_minute", "break_minutes", "sick_minutes"); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "saved", "Hours saved.")
	return web.Redirect("/hours?day=" + entry.WorkedOn.String())
}
