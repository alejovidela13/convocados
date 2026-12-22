package models

import (
	"encoding/json"
	"time"
)

// AcreditacionIdentidad representa un procedimiento
// de comprobacion de identidad asociado a un usuario
// y a un jugador.
type AcreditacionIdentidad struct {
	ID              uint64
	UsuarioID       uint64
	JugadorID       uint64
	Finalidad       string
	IniciadoEn      time.Time
	Estado          string
	Metodo          *string
	ResueltoEn      *time.Time
	Resultado       *string
	EvidenciaMinima json.RawMessage
}

// EstaResuelta indica si el procedimiento tiene
// registrada una fecha de resolucion.
func (a AcreditacionIdentidad) EstaResuelta() bool {
	return a.ResueltoEn != nil
}

// TieneEvidencia indica si existe evidencia registrada.
func (a AcreditacionIdentidad) TieneEvidencia() bool {
	return len(a.EvidenciaMinima) > 0 &&
		string(a.EvidenciaMinima) != "null"
}
