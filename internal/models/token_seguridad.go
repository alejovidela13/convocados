package models

import "time"

// TokenSeguridad representa un token asociado
// a una finalidad específica de seguridad.
type TokenSeguridad struct {
	ID             uint64
	UsuarioID      *uint64
	JugadorID      *uint64
	PartidoID      *uint64
	HashToken      [32]byte
	Finalidad      string
	EmitidoEn      time.Time
	VenceEn        time.Time
	Estado         string
	UsadoEn        *time.Time
	RevocadoEn     *time.Time
	EmailPendiente *string
}

// EstaVencido indica si se alcanzó o superó
// la fecha de vencimiento del token.
func (t TokenSeguridad) EstaVencido(ahora time.Time) bool {
	return !ahora.Before(t.VenceEn)
}

// FueUtilizado indica si el token tiene
// registrada una fecha de utilización.
func (t TokenSeguridad) FueUtilizado() bool {
	return t.UsadoEn != nil
}

// EstaRevocado indica si el token tiene
// registrada una fecha de revocación.
func (t TokenSeguridad) EstaRevocado() bool {
	return t.RevocadoEn != nil
}
