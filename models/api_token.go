package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/model"
)

// Token de acceso para clientes sin sesión (app móvil). Solo se guarda su SHA-256:
// el texto plano se entrega una vez, al crearlo.
type ApiToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func IssueToken(ctx context.Context, user *User, name string) (string, error) {
	plain := rand.Text() + rand.Text()

	token := ApiToken{UserID: user.ID, Name: name, TokenHash: HashToken(plain)}
	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return plain, nil
}
