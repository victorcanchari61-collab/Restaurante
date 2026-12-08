package apitokens

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Guard de la API: lee el token del encabezado Authorization: Bearer.
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.ApiToken]().
		WhereEq("token_hash", models.HashToken(plain)).
		WhereRelationEq("user", "activo", true).
		With("user").
		First(r)
	if _, err := auth.Found(&token, err); err != nil || token.User == nil {
		return nil, err
	}

	if err := model.Update(r, &token, db.Values{"last_used_at": time.Now()}); err != nil {
		return nil, err
	}

	return token.User, nil
}
