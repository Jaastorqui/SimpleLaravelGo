package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_000000_add_username_and_seed_admin", Run: addUsernameAndSeedAdmin},
	{Name: "2026_12_03_000000_create_work_entries_table", Run: createWorkEntriesTable},
	{Name: "2026_12_03_000001_add_sick_minutes_to_work_entries", Run: addSickMinutesToWorkEntries},
	{Name: "2026_12_03_000002_create_holiday_calendars_table", Run: createHolidayCalendarsTable},
}
