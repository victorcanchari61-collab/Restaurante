package me

import (
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	permissions, err := user.PermissionNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"user": user, "permissions": permissions})
}
