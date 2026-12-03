package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/tests"
)

func TestWorkHoursRequireSignIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/hours?day=2026-12-31").AssertRedirect("/login")
	client.Post("/hours", nil).AssertRedirect("/login")
}

func TestWorkHoursUseTheSelectedWeekAndCalendarYear(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.Post("/hours", url.Values{
		"day": {"2026-12-31"}, "start": {"08:00"}, "end": {"16:00"}, "breakMinutes": {"30"},
	}).AssertRedirect("/hours?day=2026-12-31")
	client.Post("/hours", url.Values{
		"day": {"2027-01-02"}, "start": {"22:00"}, "end": {"02:00"}, "breakMinutes": {"15"},
	}).AssertRedirect("/hours?day=2027-01-02")

	client.Get("/hours?day=2026-12-31").AssertOK().AssertInertia("WorkHours").
		AssertProp("weekNumber", 53).
		AssertProp("weekTotals.worked", 675).
		AssertProp("weekTotals.balance", 225).
		AssertProp("yearTotals.worked", 450).
		AssertProp("yearTotals.balance", 0)
	client.Get("/hours?day=2027-01-02").AssertOK().AssertInertia("WorkHours").
		AssertProp("yearTotals.worked", 225)

	client.Post("/hours", url.Values{
		"day": {"2026-12-31"}, "start": {"07:20"}, "end": {"15:40"}, "breakMinutes": {"30"},
	}).AssertRedirect("/hours?day=2026-12-31")
	client.AssertDatabaseCount("work_entries", 2)
	client.AssertDatabaseHas("work_entries", db.Values{"user_id": user.ID, "start_minute": 440})
	client.Get("/hours?day=2026-12-31").AssertInertia("WorkHours").
		AssertProp("yearTotals.worked", 470).
		AssertProp("yearTotals.balance", 20)

	other := client.Create(factories.User)
	client.ActingAs(&other).Get("/hours?day=2026-12-31").AssertInertia("WorkHours").
		AssertProp("weekTotals.worked", 0).
		AssertProp("yearTotals.worked", 0)
}

func TestHolidayAndSickLeaveAdjustTheWeekAndYearBalances(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("nagerholidays.com/api/v4/Holidays/NO/2026", httpclienttest.Text(`[
		{"date":"2026-04-02","name":"Maundy Thursday","countryCode":"NO","nationalHoliday":true,"holidayTypes":["Public"]},
		{"date":"2026-04-03","name":"Good Friday","countryCode":"NO","nationalHoliday":true,"holidayTypes":["Public"]},
		{"date":"2026-04-01","name":"Bank closure","countryCode":"NO","nationalHoliday":true,"holidayTypes":["Bank"]}
	]`))
	client.Attempt(jobs.SyncNorwegianHolidays{Year: 2026}).AssertSucceeded()
	user := client.Create(factories.User)
	signedIn := client.ActingAs(&user)
	signedIn.Post("/hours", url.Values{"day": {"2026-03-30"}, "sickMinutes": {"450"}}).
		AssertRedirect("/hours?day=2026-03-30")
	signedIn.Post("/hours", url.Values{
		"day": {"2026-04-01"}, "start": {"08:00"}, "end": {"13:45"}, "breakMinutes": {"15"}, "sickMinutes": {"120"},
	}).AssertRedirect("/hours?day=2026-04-01")
	signedIn.Post("/hours", url.Values{"day": {"2026-04-03"}, "start": {"08:00"}, "end": {"09:00"}}).
		AssertRedirect("/hours?day=2026-04-03")
	signedIn.From("/hours?day=2026-04-02").Post("/hours", url.Values{"day": {"2026-04-02"}, "sickMinutes": {"450"}}).
		AssertRedirectBackWithErrors("sickMinutes")

	signedIn.Get("/hours?day=2026-04-02").AssertInertia("WorkHours").
		AssertProp("weekReady", true).
		AssertProp("days.2.holiday", "").
		AssertProp("days.3.holiday", "Maundy Thursday").
		AssertProp("days.4.totals.balance", 60).
		AssertProp("weekTotals.worked", 390).
		AssertProp("weekTotals.sick", 570).
		AssertProp("weekTotals.balance", 60).
		AssertProp("yearTotals.sick", 570).
		AssertProp("yearTotals.balance", 60)
}

func TestMissingHolidayCalendarQueuesOneImport(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	signedIn := client.ActingAs(&user)

	for range 2 {
		signedIn.Get("/hours?day=2026-04-02").AssertInertia("WorkHours").AssertProp("weekReady", false)
	}
	queued.AssertPushedTimes[jobs.SyncNorwegianHolidays](1)
}

func TestWorkHoursRejectAnInvalidBreak(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/hours").Post("/hours", url.Values{
		"day": {"2026-12-03"}, "start": {"08:00"}, "end": {"08:30"}, "breakMinutes": {"30"},
	}).AssertRedirectBackWithErrors("breakMinutes")
	client.AssertDatabaseCount("work_entries", 0)
}
