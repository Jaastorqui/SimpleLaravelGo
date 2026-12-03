package jobs

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

type SyncNorwegianHolidays struct {
	Year int
}

type holiday struct {
	Date            date.Date `json:"date"`
	Name            string    `json:"name"`
	CountryCode     string    `json:"countryCode"`
	NationalHoliday bool      `json:"nationalHoliday"`
	HolidayTypes    []string  `json:"holidayTypes"`
}

func (j SyncNorwegianHolidays) Handle(ctx context.Context) error {
	years := []int{j.Year}
	if j.Year == 0 {
		current := date.Today(ctx).Year
		years = []int{current - 1, current, current + 1}
	}

	calendars := make([]models.HolidayCalendar, 0, len(years))
	for _, year := range years {
		url := fmt.Sprintf("https://nagerholidays.com/api/v4/Holidays/NO/%d", year)
		response, err := httpclient.Timeout(10 * time.Second).GetJSON[[]holiday](ctx, url)
		if err != nil {
			return fmt.Errorf("fetch Norwegian holidays for %d: %w", year, err)
		}

		dates := make(map[string]string)
		for _, holiday := range response {
			if holiday.CountryCode != "NO" || !holiday.NationalHoliday || !slices.Contains(holiday.HolidayTypes, "Public") {
				continue
			}
			name := strings.TrimSpace(holiday.Name)
			if holiday.Date.Year != year || name == "" {
				return fmt.Errorf("invalid Norwegian holiday in the %d calendar", year)
			}
			day := holiday.Date.String()
			if prior := dates[day]; prior != "" && prior != name {
				name = prior + " / " + name
			}
			dates[day] = name
		}
		if len(dates) == 0 {
			return fmt.Errorf("no Norwegian public holidays returned for %d", year)
		}
		calendars = append(calendars, models.HolidayCalendar{Year: year, Dates: db.NewJSON(dates)})
	}

	_, err := model.Upsert(ctx, calendars, []string{"year"}, "dates")
	return err
}
