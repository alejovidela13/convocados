package models

import "time"

// Estado confirmado por la restriccion de asignaciones activas.
const (
	EstadoAsignacionRolActiva = "activa"
)

// AsignacionRol representa la vinculacion de un usuario
// con un rol del sistema.
type AsignacionRol struct {
	ID              uint64
	UsuarioID       uint64
	RolID           uint64
	Estado          string
	AsignadoEn      time.Time
	RevocadoEn      *time.Time
	Motivo          *string
	UsuarioActivoID *uint64
	RolActivoID     *uint64
}

// EstaActiva indica si la asignacion se encuentra activa
// y no tiene registrada una revocacion.
func (a AsignacionRol) EstaActiva() bool {
	return a.Estado == EstadoAsignacionRolActiva &&
		a.RevocadoEn == nil
}
