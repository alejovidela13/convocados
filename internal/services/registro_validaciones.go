package services

import (
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/alejovidela13/convocados/internal/auth"
)

type RegistroParams struct {
	NombreCompleto  string
	FechaNacimiento string
	LocalidadID     uint64
	Telefono        string
	Email           string
	Password        string
}

type DatosRegistroValidados struct {
	NombreCompleto  string
	FechaNacimiento time.Time
	LocalidadID     uint64
	Telefono        string
	Email           string
	Password        string
}

type ErroresValidacion map[string]string

func (e ErroresValidacion) Error() string {
	return "los datos ingresados no son validos"
}

func ValidarRegistro(
	params RegistroParams,
	ahora time.Time,
) (DatosRegistroValidados, error) {

	var datos DatosRegistroValidados
	errores := make(ErroresValidacion)

	nombre := strings.Join(
		strings.Fields(params.NombreCompleto), " ",
	)

	if !utf8.ValidString(params.NombreCompleto) ||
		utf8.RuneCountInString(nombre) < 2 ||
		utf8.RuneCountInString(nombre) > 150 ||
		contieneCaracteresControl(params.NombreCompleto) {

		errores["nombre_completo"] =
			"Ingresá un nombre válido."
	} else {
		datos.NombreCompleto = nombre
	}

	nacimiento, err := time.ParseInLocation(
		"2006-01-02",
		params.FechaNacimiento,
		ahora.Location(),
	)

	if err != nil || nacimiento.Year() < 1900 {
		errores["fecha_nacimiento"] =
			"Ingresá una fecha de nacimiento válida."
	} else if nacimiento.After(ahora) {
		errores["fecha_nacimiento"] =
			"La fecha de nacimiento no puede ser futura."
	} else if calcularEdad(nacimiento, ahora) < 18 {
		errores["fecha_nacimiento"] =
			"Debés tener al menos 18 años."
	} else {
		datos.FechaNacimiento = nacimiento
	}

	if params.LocalidadID == 0 {
		errores["localidad"] =
			"Seleccioná una localidad."
	} else {
		datos.LocalidadID = params.LocalidadID
	}

	telefono, err := NormalizarTelefono(params.Telefono)
	if err != nil {
		errores["telefono"] =
			"Ingresá un teléfono con código de país y área."
	} else {
		datos.Telefono = telefono
	}

	email, err := NormalizarEmail(params.Email)
	if err != nil {
		errores["email"] =
			"Ingresá un correo electrónico válido."
	} else {
		datos.Email = email
	}

	if err := auth.ValidarLongitudPassword(
		params.Password,
	); err != nil {
		errores["password"] =
			"La contraseña debe tener al menos 8 caracteres y no superar 1024 bytes."
	} else if passwordComun(params.Password) {
		errores["password"] =
			"Elegí una contraseña menos predecible."
	} else {
		datos.Password = params.Password
	}

	if len(errores) > 0 {
		return DatosRegistroValidados{}, errores
	}

	return datos, nil
}

func NormalizarEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if email == "" ||
		len(email) > 254 ||
		contieneCaracteresControl(email) {
		return "", fmt.Errorf("email invalido")
	}

	direccion, err := mail.ParseAddress(email)
	if err != nil ||
		direccion.Name != "" ||
		direccion.Address != email {

		return "", fmt.Errorf("email invalido")
	}

	partes := strings.Split(email, "@")

	if len(partes) != 2 ||
		len(partes[0]) > 64 ||
		!strings.Contains(partes[1], ".") {

		return "", fmt.Errorf("email invalido")
	}

	for _, caracter := range email {
		if caracter > 127 || unicode.IsSpace(caracter) {
			return "", fmt.Errorf("email no soportado")
		}
	}

	return email, nil
}

// NormalizarTelefono admite el formato internacional
// con separadores habituales. No verifica titularidad
// ni confirma que el numero exista.
func NormalizarTelefono(telefono string) (string, error) {
	telefono = strings.TrimSpace(telefono)

	var resultado strings.Builder

	for i, caracter := range telefono {
		switch {
		case caracter == '+' && i == 0:
			resultado.WriteRune(caracter)

		case caracter >= '0' && caracter <= '9':
			resultado.WriteRune(caracter)

		case caracter == ' ' ||
			caracter == '-' ||
			caracter == '(' ||
			caracter == ')':
			continue

		default:
			return "", fmt.Errorf("telefono invalido")
		}
	}

	normalizado := resultado.String()

	if !strings.HasPrefix(normalizado, "+") ||
		len(normalizado) < 9 ||
		len(normalizado) > 16 ||
		normalizado[1] == '0' {

		return "", fmt.Errorf("telefono invalido")
	}

	return normalizado, nil
}

func calcularEdad(
	nacimiento time.Time,
	ahora time.Time,
) int {

	edad := ahora.Year() - nacimiento.Year()

	if ahora.Month() < nacimiento.Month() ||
		(ahora.Month() == nacimiento.Month() &&
			ahora.Day() < nacimiento.Day()) {

		edad--
	}

	return edad
}

func contieneCaracteresControl(valor string) bool {
	for _, caracter := range valor {
		if unicode.IsControl(caracter) {
			return true
		}
	}

	return false
}

// Bloqueo inicial de contrasenas comunes.
// Debe ampliarse antes del despliegue publico.
func passwordComun(password string) bool {
	normalizada := strings.ToLower(
		strings.TrimSpace(password),
	)

	comunes := map[string]struct{}{
		"12345678":      {},
		"123456789":     {},
		"1234567890":    {},
		"password":      {},
		"password123":   {},
		"qwerty123":     {},
		"qwertyuiop":    {},
		"contraseña":    {},
		"contrasena":    {},
		"1234abcd":      {},
		"convocados":    {},
		"convocados123": {},
		"87654321":      {},
		"11111111":      {},
		"00000000":      {},
	}

	if _, existe := comunes[normalizada]; existe {
		return true
	}

	caracteres := []rune(normalizada)

	if len(caracteres) > 0 {
		todosIguales := true

		for _, caracter := range caracteres {
			if caracter != caracteres[0] {
				todosIguales = false
				break
			}
		}

		if todosIguales {
			return true
		}
	}

	return false
}
