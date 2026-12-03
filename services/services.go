package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	AdminPassword string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{AdminPassword: env.String("CLOCKAPP_ADMIN_PASSWORD", "")}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
