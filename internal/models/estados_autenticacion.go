package models

const (
	EstadoUsuarioPendiente   = "pendiente"
	EstadoUsuarioActivo      = "activo"
	EstadoUsuarioDesactivado = "desactivado"
)

const (
	EstadoIdentidadRegistrada = "registrada"
	EstadoIdentidadInvitada   = "invitada"
)

const (
	TipoAutenticacionPassword = "contrasena"
	TipoAutenticacionGoogle   = "google"
)

const (
	EstadoMetodoAutenticacionActivo   = "activo"
	EstadoMetodoAutenticacionRevocado = "revocado"
)

const (
	FinalidadTokenVerificacionEmail = "verificacion_email"
	FinalidadTokenRecuperacion      = "recuperacion_contrasena"
	FinalidadTokenCambioEmail       = "cambio_email"
)

const (
	EstadoTokenVigente  = "vigente"
	EstadoTokenUsado    = "usado"
	EstadoTokenRevocado = "revocado"
)
