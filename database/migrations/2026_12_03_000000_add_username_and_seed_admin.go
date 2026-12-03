package migrations

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/schema"
)

func addUsernameAndSeedAdmin(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("username").Nullable().Unique()
	}); err != nil {
		return err
	}

	cfg := config.From(ctx)
	if cfg.App.Env != config.Local && cfg.App.Env != config.Testing {
		return nil
	}

	password, err := (hash.Hasher{Rounds: cfg.Hashing.Rounds}).Make("password")
	if err != nil {
		return err
	}
	return db.Table("users").Insert(ctx, db.Values{
		"name":       "Admin",
		"username":   "admin",
		"email":      "admin@example.test",
		"password":   password,
		"created_at": db.Raw("CURRENT_TIMESTAMP"),
		"updated_at": db.Raw("CURRENT_TIMESTAMP"),
	})
}
