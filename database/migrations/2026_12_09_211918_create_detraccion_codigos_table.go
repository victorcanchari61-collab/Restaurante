package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// El catálogo de bienes y servicios sujetos a detracción (SPOT, anexos 2 y 3 de la R.S. 183-2004/SUNAT
// y modificatorias): cada código con su porcentaje y el monto desde el que aplica. Se carga con las
// tasas vigentes conocidas y el administrador las corrige si SUNAT las cambia.
func createDetraccionCodigosTable(ctx context.Context) error {
	err := schema.Create(ctx, "detraccion_codigos", func(table *schema.Blueprint) {
		table.ID()
		table.String("codigo").Length(3).Unique()
		table.String("descripcion").Length(150)
		table.Decimal("porcentaje", 5, 2)
		table.Decimal("minimo", 12, 2).Default(700)
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	ahora := time.Now()
	filas := make([]db.Values, 0, len(codigosDetraccion))
	for _, c := range codigosDetraccion {
		filas = append(filas, db.Values{
			"codigo": c.codigo, "descripcion": c.descripcion, "porcentaje": c.porcentaje, "minimo": c.minimo,
			"activo": true, "created_at": ahora, "updated_at": ahora,
		})
	}

	return db.Table("detraccion_codigos").Insert(ctx, filas...)
}

var codigosDetraccion = []struct {
	codigo, descripcion, porcentaje, minimo string
}{
	{"001", "Azúcar y melaza de caña", "10", "700"},
	{"003", "Alcohol etílico", "10", "700"},
	{"004", "Recursos hidrobiológicos", "4", "700"},
	{"005", "Maíz amarillo duro", "4", "700"},
	{"008", "Madera", "4", "700"},
	{"009", "Arena y piedra", "10", "700"},
	{"010", "Residuos, subproductos, desechos, recortes y desperdicios", "15", "700"},
	{"012", "Intermediación laboral y tercerización", "12", "700"},
	{"014", "Carnes y despojos comestibles", "4", "700"},
	{"016", "Aceite de pescado", "10", "700"},
	{"017", "Harina, polvo y pellets de pescado y demás invertebrados acuáticos", "4", "700"},
	{"019", "Arrendamiento de bienes muebles", "10", "700"},
	{"020", "Mantenimiento y reparación de bienes muebles", "12", "700"},
	{"021", "Movimiento de carga", "10", "700"},
	{"022", "Otros servicios empresariales", "12", "700"},
	{"023", "Leche", "4", "700"},
	{"024", "Comisión mercantil", "10", "700"},
	{"025", "Fabricación de bienes por encargo", "10", "700"},
	{"026", "Servicio de transporte de personas", "10", "700"},
	{"027", "Servicio de transporte de carga", "4", "400"},
	{"030", "Contratos de construcción", "4", "700"},
	{"031", "Oro gravado con el IGV", "10", "700"},
	{"034", "Minerales metálicos no auríferos", "10", "700"},
	{"035", "Bienes exonerados del IGV", "1.5", "700"},
	{"037", "Demás servicios gravados con el IGV", "12", "700"},
	{"039", "Minerales no metálicos", "10", "700"},
	{"040", "Bien inmueble gravado con IGV", "4", "700"},
}
