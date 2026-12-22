package models

import "time"

// Usuario representa una cuenta registrada en Convocados.
//
// La identidad deportiva y las credenciales de acceso
// se administran mediante modelos independientes.
type Usuario struct {
	ID                uint64
	Email             *string
	Estado            string
	RegistradoEn      time.Time
	EmailVerificadoEn *time.Time
	DesactivadoEn     *time.Time
	UltimoAccesoEn    *time.Time
	AnonimizadoEn     *time.Time
}

// TieneEmailVerificado indica si existe un correo
// electrónico asociado y verificado.
func (u Usuario) TieneEmailVerificado() bool {
	return u.Email != nil &&
		*u.Email != "" &&
		u.EmailVerificadoEn != nil
}

// EstaAnonimizado indica si los datos personales
// de la cuenta fueron anonimizados.
func (u Usuario) EstaAnonimizado() bool {
	return u.AnonimizadoEn != nil
}
