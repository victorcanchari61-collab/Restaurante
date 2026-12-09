package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// BitacoraDias es cuántos días se guarda la bitácora antes de borrarla.
	BitacoraDias int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		BitacoraDias: env.Int("BITACORA_DIAS", 365),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
