// Package reglas reúne las reglas de validación con sus mensajes en español.
// Laravel Go trae los mensajes en inglés y no tiene un idioma global; cada regla
// los reemplaza con Message, y cada campo pone su nombre visible con Label.
package reglas

import (
	"go.laravel.com/validation/rule"
)

var (
	Requerido = rule.Required.Message("El campo :attribute es obligatorio.")
	Email     = rule.Email.Message("El campo :attribute debe ser un correo electrónico válido.")
)

// NoEsNumero es el mensaje para un valor que no cabe en un campo numérico; va en rule.Field(...).Invalid.
const NoEsNumero = "El campo :attribute debe ser un número."

func MaxTexto(n int) rule.Check {
	return rule.Max(n).Message("El campo :attribute no debe tener más de :max caracteres.")
}

func MinTexto(n int) rule.Check {
	return rule.Min(n).Message("El campo :attribute debe tener al menos :min caracteres.")
}

func MinNumero(n int) rule.Check {
	return rule.Min(n).Message("El campo :attribute debe ser al menos :min.")
}

func MaxNumero(n int) rule.Check {
	return rule.Max(n).Message("El campo :attribute no debe ser mayor que :max.")
}

func Formato(patron, mensaje string) rule.Check {
	return rule.Regex(patron).Message(mensaje)
}

func Opcion(valores ...string) rule.Check {
	return rule.In(valores...).Message("El campo :attribute no es una opción válida.")
}
