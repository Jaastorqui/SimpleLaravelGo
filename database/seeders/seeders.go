package seeders

import (
	"context"
	"errors"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	password := services.From(ctx).AdminPassword
	if strings.TrimSpace(password) == "" {
		return errors.New("set CLOCKAPP_ADMIN_PASSWORD before seeding the admin login")
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	admin, created, err := model.FirstOrCreate[models.User](ctx, db.Values{"username": "admin"}, db.Values{
		"name":     "Admin",
		"email":    "admin@example.test",
		"password": hashed,
	})
	if err != nil {
		return err
	}
	if created || hash.Check(password, admin.Password) {
		return nil
	}

	return model.Update(ctx, &admin, db.Values{"password": hashed, "remember_token": nil})
}
