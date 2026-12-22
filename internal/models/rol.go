package models

// Codigos de los roles disponibles en Convocados.
const (
	RolUsuarioRegistrado            = "usuario_registrado"
	RolAdministradorEstablecimiento = "administrador_establecimiento"
	RolGestorInterno                = "gestor_interno"
)

// Rol representa un rol del catalogo de autorizacion.
type Rol struct {
	ID          uint64
	Codigo      string
	Nombre      string
	Descripcion *string
}
