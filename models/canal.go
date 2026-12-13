package models

import (
	"slices"
	"strings"

	"go.laravel.com/numeric"
)

// Canales por los que entra un plato: el salón (mesa), para llevar, delivery y la carta QR.
const (
	CanalMesa     = PedidoEnMesa
	CanalLlevar   = PedidoParaLlevar
	CanalDelivery = PedidoDelivery
	CanalQR       = "qr"
)

var Canales = []string{CanalMesa, CanalLlevar, CanalDelivery, CanalQR}

// CanalDe es el canal de un pedido según su tipo (un pedido QR confirmado entra por CanalQR).
func CanalDe(pedido Pedido) string {
	if slices.Contains(Canales, pedido.Tipo) {
		return pedido.Tipo
	}

	return CanalMesa
}

// PrecioEn es el precio del producto en el canal: el del canal si lo tiene, si no el del salón.
func (p Producto) PrecioEn(canal string) numeric.Decimal {
	var propio *numeric.Decimal
	switch canal {
	case CanalLlevar:
		propio = p.PrecioLlevar
	case CanalDelivery:
		propio = p.PrecioDelivery
	case CanalQR:
		propio = p.PrecioQr
	}
	if propio == nil {
		return p.Precio
	}

	return *propio
}

// EnCanal es el producto con el precio del canal, para armarlo o mostrarlo en ese canal.
func (p Producto) EnCanal(canal string) Producto {
	p.Precio = p.PrecioEn(canal)

	return p
}

// ListaCanales guarda los canales elegidos como "mesa,qr"; ninguno o todos es todos (nil).
func ListaCanales(elegidos []string) *string {
	var lista []string
	for _, c := range Canales {
		if slices.Contains(elegidos, c) {
			lista = append(lista, c)
		}
	}
	if len(lista) == 0 || len(lista) == len(Canales) {
		return nil
	}

	return new(strings.Join(lista, ","))
}
