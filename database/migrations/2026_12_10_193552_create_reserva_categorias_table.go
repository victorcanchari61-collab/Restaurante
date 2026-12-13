package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Las categorías de reserva (cumpleaños, corporativo…) son de toda la empresa. Se cargan las de
// siempre y cada empresa las ajusta.
func createReservaCategoriasTable(ctx context.Context) error {
	err := schema.Create(ctx, "reserva_categorias", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre").Length(60).Unique()
		table.String("color").Length(7).Nullable()
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	ahora := time.Now()
	filas := []db.Values{}
	for _, c := range [][2]string{
		{"Cumpleaños", "#ec4899"}, {"Corporativo", "#2563eb"}, {"Aniversario", "#e11d48"},
		{"Reunión", "#0d9488"}, {"Otro", "#64748b"},
	} {
		filas = append(filas, db.Values{"nombre": c[0], "color": c[1], "activo": true, "created_at": ahora, "updated_at": ahora})
	}

	return db.Table("reserva_categorias").Insert(ctx, filas...)
}
