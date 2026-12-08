package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Los usuarios desactivados no pueden iniciar sesión y pierden la sesión abierta.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("activo", true).Find(ctx, id)

	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereEq("activo", true).WhereEq("email", email).First(ctx)

	return auth.Found(&user, err)
}
