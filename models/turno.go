package models

import (
	"time"

	"go.laravel.com/date"
)

// Cómo cumplió un empleado su turno del día.
const (
	AsistenciaPuntual   = "puntual"
	AsistenciaTardanza  = "tardanza"
	AsistenciaFalta     = "falta"
	AsistenciaPendiente = "pendiente"
	AsistenciaDescanso  = "descanso"
	AsistenciaSinTurno  = "sin_turno"
)

// Turno es un horario de trabajo de la sucursal (Mañana 07:00–15:00). Si el fin es antes que el
// inicio, el turno termina al día siguiente. Tolerancia son los minutos de gracia para entrar.
type Turno struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	Nombre     string    `json:"nombre"`
	Inicio     string    `json:"inicio"`
	Fin        string    `json:"fin"`
	Tolerancia int       `json:"tolerancia"`
	Activo     bool      `json:"activo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Coberturas []TurnoCobertura `json:"coberturas,omitzero" model:"has_many"`
}

func (Turno) TableName() string {
	return "turnos"
}

// MinutosTarde son los minutos entre el inicio del turno y la entrada; 0 si llegó antes. Una
// entrada a más de 12 horas del inicio se cuenta del otro lado de la medianoche.
func (t Turno) MinutosTarde(entrada string) int {
	diferencia := minutos(entrada) - minutos(t.Inicio)
	switch {
	case diferencia > 12*60:
		diferencia -= 24 * 60
	case diferencia < -12*60:
		diferencia += 24 * 60
	}

	return max(0, diferencia)
}

func minutos(hora string) int {
	t, err := time.Parse("15:04", hora)
	if err != nil {
		return 0
	}

	return t.Hour()*60 + t.Minute()
}

// TurnoCobertura es cuántos empleados de un cargo necesita el turno: todos los días (Dia 0) o un
// día de la semana (1 lunes … 7 domingo), que manda sobre el de todos los días.
type TurnoCobertura struct {
	ID        int64     `json:"id"`
	TurnoID   int64     `json:"turno_id"`
	Cargo     string    `json:"cargo"`
	Dia       int       `json:"dia"`
	Minimo    int       `json:"minimo"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (TurnoCobertura) TableName() string {
	return "turno_coberturas"
}

// TurnoAsignacion es lo que le toca a un empleado un día: un turno o, sin turno, descanso.
type TurnoAsignacion struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	EmpleadoID int64     `json:"empleado_id"`
	Fecha      date.Date `json:"fecha"`
	TurnoID    *int64    `json:"turno_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Turno *Turno `json:"turno,omitzero" model:"belongs_to"`
}

func (TurnoAsignacion) TableName() string {
	return "turno_asignaciones"
}

// DiaSemana es el día de la semana de la fecha, de 1 (lunes) a 7 (domingo).
func DiaSemana(d date.Date) int {
	if d.Weekday() == time.Sunday {
		return 7
	}

	return int(d.Weekday())
}

// Lunes es el lunes de la semana de la fecha.
func Lunes(d date.Date) date.Date {
	return d.AddDays(1 - DiaSemana(d))
}

// Puntualidad es cómo le fue a un empleado con su turno de un día.
type Puntualidad struct {
	EmpleadoID   int64  `json:"empleado_id"`
	Turno        *Turno `json:"turno"`
	Estado       string `json:"estado"`
	MinutosTarde int    `json:"minutos_tarde"`
}

// Puntual compara la marca del día con lo que le tocaba al empleado. Sin marca, es falta cuando ya
// pasó la tolerancia de su turno (o el día); antes, está pendiente.
func Puntual(empleadoID int64, asignacion *TurnoAsignacion, marca *Asistencia, fecha date.Date, ahora time.Time) Puntualidad {
	p := Puntualidad{EmpleadoID: empleadoID, Estado: AsistenciaSinTurno}
	if asignacion == nil {
		return p
	}
	if asignacion.Turno == nil {
		p.Estado = AsistenciaDescanso
		return p
	}

	turno := *asignacion.Turno
	p.Turno = &turno
	if marca != nil {
		p.MinutosTarde = turno.MinutosTarde(marca.Entrada)
		p.Estado = AsistenciaPuntual
		if p.MinutosTarde > turno.Tolerancia {
			p.Estado = AsistenciaTardanza
		}
		return p
	}

	hoy := date.Of(ahora)
	limite := minutos(turno.Inicio) + turno.Tolerancia
	if fecha.Before(hoy) || (fecha == hoy && ahora.Hour()*60+ahora.Minute() > limite) {
		p.Estado = AsistenciaFalta
	} else {
		p.Estado = AsistenciaPendiente
	}

	return p
}
