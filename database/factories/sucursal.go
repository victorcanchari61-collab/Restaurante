package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Sucursal = factory.New(func(fake *factory.Faker) models.Sucursal {
	return models.Sucursal{
		Nombre:    fake.Company(),
		Direccion: fake.StreetAddress(),
		Impuesto:  numeric.MustParse("18.00"),
		Activo:    true,
	}
})
