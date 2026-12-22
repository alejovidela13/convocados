package models

import "time"

// MetodoAutenticacion representa un mecanismo de acceso
// asociado a una cuenta de usuario.
type MetodoAutenticacion struct {
	ID                     uint64
	UsuarioID              uint64
	Tipo                   string
	Estado                 string
	HashContrasena         *string
	IdentificadorProveedor *string
	Proveedor              *string
	VinculadoEn            time.Time
	UltimoUsoEn            *time.Time
}

// TieneContrasena indica si el método dispone
// de un hash de contraseña almacenado.
func (m MetodoAutenticacion) TieneContrasena() bool {
	return m.HashContrasena != nil &&
		*m.HashContrasena != ""
}

// TieneProveedorExterno indica si el método está
// asociado a una identidad de un proveedor externo.
func (m MetodoAutenticacion) TieneProveedorExterno() bool {
	return m.Proveedor != nil &&
		*m.Proveedor != "" &&
		m.IdentificadorProveedor != nil &&
		*m.IdentificadorProveedor != ""
}
