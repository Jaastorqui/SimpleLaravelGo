package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHolidayCalendarsTable(ctx context.Context) error {
	return schema.Create(ctx, "holiday_calendars", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("year").Unique()
		table.JSONB("dates")
	})
}
