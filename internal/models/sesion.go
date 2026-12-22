package models

import "time"

// Sesion representa una sesión autenticada
// asociada a una cuenta de usuario.
type Sesion struct {
	ID                      uint64
	UsuarioID               uint64
	HashToken               [32]byte
	Alcance                 string
	CreadoEn                time.Time
	VenceEn                 time.Time
	UltimaActividadEn       *time.Time
	Estado                  string
	RevocadoEn              *time.Time
	MotivoRevocacion        *string
	UltimaReautenticacionEn *time.Time
}

// EstaVencida indica si se alcanzó o superó
// la fecha de vencimiento de la sesión.
func (s Sesion) EstaVencida(ahora time.Time) bool {
	return !ahora.Before(s.VenceEn)
}

// EstaRevocada indica si la sesión tiene
// registrada una fecha de revocación.
func (s Sesion) EstaRevocada() bool {
	return s.RevocadoEn != nil
}
