package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "work_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Date("worked_on")
		table.SmallInteger("start_minute")
		table.SmallInteger("end_minute")
		table.SmallInteger("break_minutes")
		table.Timestamps()
		table.Unique("user_id", "worked_on")
	})
}
