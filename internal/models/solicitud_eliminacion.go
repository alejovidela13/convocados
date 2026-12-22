package models

import "time"

// Estado confirmado por la restriccion de solicitudes
// de eliminacion pendientes.
const (
	EstadoSolicitudEliminacionPendiente = "pendiente"
)

// SolicitudEliminacion representa el procedimiento
// de eliminacion de una cuenta de usuario.
type SolicitudEliminacion struct {
	ID                      uint64
	UsuarioID               uint64
	SolicitadoEn            time.Time
	LimiteEn                time.Time
	Estado                  string
	EstadoAnterior          *string
	DesistidoEn             *time.Time
	EjecutadoEn             *time.Time
	ConservacionExcepcional *string
	UsuarioPendienteID      *uint64
}

// EstaPendiente indica si la solicitud permanece
// pendiente y no fue desistida ni ejecutada.
func (s SolicitudEliminacion) EstaPendiente() bool {
	return s.Estado == EstadoSolicitudEliminacionPendiente &&
		s.DesistidoEn == nil &&
		s.EjecutadoEn == nil
}

// PlazoCumplido indica si se alcanzo o supero
// la fecha limite del periodo de espera.
func (s SolicitudEliminacion) PlazoCumplido(ahora time.Time) bool {
	return !ahora.Before(s.LimiteEn)
}

// FueDesistida indica si el usuario desistio
// del procedimiento de eliminacion.
func (s SolicitudEliminacion) FueDesistida() bool {
	return s.DesistidoEn != nil
}

// FueEjecutada indica si el procedimiento
// de eliminacion fue ejecutado.
func (s SolicitudEliminacion) FueEjecutada() bool {
	return s.EjecutadoEn != nil
}
