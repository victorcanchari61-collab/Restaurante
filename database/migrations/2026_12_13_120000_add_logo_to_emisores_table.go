package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El logo va en la representación impresa de los comprobantes; se guarda como data URL (PNG o JPG).
func addLogoToEmisoresTable(ctx context.Context) error {
	return schema.Alter(ctx, "emisores", func(table *schema.Blueprint) {
		table.MediumText("logo").Nullable().After("certificado_vence")
	})
}
