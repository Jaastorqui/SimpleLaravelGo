package commands

import (
	"context"

	"go.laravel.com/console"

	"app/jobs"
)

type SyncHolidays struct{}

func (*SyncHolidays) Name() string        { return "holidays:sync" }
func (*SyncHolidays) Description() string { return "Import Norwegian public holidays" }

func (*SyncHolidays) Run(ctx context.Context, c *console.Console) error {
	if err := (jobs.SyncNorwegianHolidays{}).Handle(ctx); err != nil {
		return err
	}
	c.Line("Norwegian holidays synced.")
	return nil
}
