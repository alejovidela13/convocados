package models

import "time"

// Jugador representa la identidad deportiva de una persona,
// independientemente de que tenga una cuenta registrada.
type Jugador struct {
	ID                   uint64
	UsuarioID            *uint64
	LocalidadID          *uint64
	NombreCompleto       *string
	TelefonoNormalizado  *string
	FechaNacimiento      *time.Time
	EstadoIdentidad      string
	MayoriaEdadDeclarada bool
	TelefonoVerificadoEn *time.Time
	CreadoEn             time.Time
	AnonimizadoEn        *time.Time
}

// TieneCuentaVinculada indica si el jugador tiene
// una cuenta de usuario asociada.
func (j Jugador) TieneCuentaVinculada() bool {
	return j.UsuarioID != nil
}

// TieneTelefonoVerificado indica si existe un teléfono
// asociado cuya titularidad fue verificada.
func (j Jugador) TieneTelefonoVerificado() bool {
	return j.TelefonoNormalizado != nil &&
		*j.TelefonoNormalizado != "" &&
		j.TelefonoVerificadoEn != nil
}

// EstaAnonimizado indica si la identidad deportiva
// fue sometida al procedimiento de anonimización.
func (j Jugador) EstaAnonimizado() bool {
	return j.AnonimizadoEn != nil
}
