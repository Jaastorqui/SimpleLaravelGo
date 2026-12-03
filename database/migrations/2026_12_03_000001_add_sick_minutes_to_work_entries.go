package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSickMinutesToWorkEntries(ctx context.Context) error {
	return schema.Alter(ctx, "work_entries", func(table *schema.Blueprint) {
		table.SmallInteger("sick_minutes").Default(0)
	})
}
