package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/bitacora"
	"app/services"
)

// LimpiarBitacora borra lo anotado en la bitácora hace más de BITACORA_DIAS días (365 si no se dice).
type LimpiarBitacora struct {
	dias int
}

func (*LimpiarBitacora) Name() string { return "bitacora:limpiar" }
func (*LimpiarBitacora) Description() string {
	return "Borra lo anotado en la bitácora hace más de BITACORA_DIAS días"
}

func (l *LimpiarBitacora) Flags(flags *flag.FlagSet) {
	flags.IntVar(&l.dias, "dias", 0, "Borrar lo anotado hace más de estos `dias` (por defecto, BITACORA_DIAS)")
}

func (l *LimpiarBitacora) Run(ctx context.Context, c *console.Console) error {
	dias := l.dias
	if dias <= 0 {
		dias = services.From(ctx).BitacoraDias
	}

	borrados, err := bitacora.Borrar(ctx, dias)
	if err != nil {
		return err
	}
	c.Successf("Se borraron %d registros de la bitácora de hace más de %d días.", borrados, dias)

	return nil
}
