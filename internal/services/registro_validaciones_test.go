package services

import (
	"errors"
	"testing"
	"time"
)

func registroValidoPrueba() RegistroParams {
	return RegistroParams{
		NombreCompleto:  "  Usuario   de Prueba  ",
		FechaNacimiento: "2000-06-15",
		LocalidadID:     1,
		Telefono:        "+54 9 263 4123456",
		Email:           " USUARIO@EXAMPLE.COM ",
		Password:        "Prueba-Segura-2026!",
	}
}

func TestValidarRegistroCorrecto(t *testing.T) {
	ahora := time.Date(
		2026, 12, 23, 12, 0, 0, 0, time.UTC,
	)

	datos, err := ValidarRegistro(
		registroValidoPrueba(), ahora,
	)
	if err != nil {
		t.Fatal(err)
	}

	if datos.NombreCompleto != "Usuario de Prueba" ||
		datos.Email != "usuario@example.com" ||
		datos.Telefono != "+5492634123456" ||
		datos.LocalidadID != 1 {

		t.Fatal("normalizacion incorrecta")
	}
}

func TestValidarRegistroCamposInvalidos(t *testing.T) {
	params := RegistroParams{
		NombreCompleto:  "",
		FechaNacimiento: "fecha-invalida",
		LocalidadID:     0,
		Telefono:        "telefono",
		Email:           "correo",
		Password:        "123",
	}

	_, err := ValidarRegistro(params, time.Now())

	var validacion ErroresValidacion

	if !errors.As(err, &validacion) {
		t.Fatal("se esperaban errores de validacion")
	}

	if len(validacion) != 6 {
		t.Fatalf(
			"se esperaban seis campos invalidos: %d",
			len(validacion),
		)
	}
}

func TestValidarRegistroEdad(t *testing.T) {
	ahora := time.Date(
		2026, 12, 23, 12, 0, 0, 0, time.UTC,
	)

	casos := []struct {
		nacimiento string
		valido     bool
	}{
		{"2008-12-23", true},
		{"2008-12-24", false},
		{"2008-12-22", true},
		{"2027-01-01", false},
		{"2000-02-30", false},
	}

	for _, caso := range casos {
		params := registroValidoPrueba()
		params.FechaNacimiento = caso.nacimiento

		_, err := ValidarRegistro(params, ahora)

		if (err == nil) != caso.valido {
			t.Fatalf(
				"resultado incorrecto para %s",
				caso.nacimiento,
			)
		}
	}
}

func TestNormalizarEmail(t *testing.T) {
	casos := []struct {
		entrada string
		valido  bool
	}{
		{" usuario@example.com ", true},
		{"USUARIO@EXAMPLE.COM", true},
		{"usuario+prueba@example.com", true},
		{"usuario", false},
		{"usuario@", false},
		{"usuario@localhost", false},
		{"Usuario <usuario@example.com>", false},
		{"usuario\n@example.com", false},
	}

	for _, caso := range casos {
		_, err := NormalizarEmail(caso.entrada)

		if (err == nil) != caso.valido {
			t.Fatalf(
				"resultado incorrecto para %q",
				caso.entrada,
			)
		}
	}
}

func TestNormalizarTelefono(t *testing.T) {
	casos := []struct {
		entrada string
		valido  bool
	}{
		{"+54 9 263 4123456", true},
		{"+54 (9) 263-4123456", true},
		{"+5492634123456", true},
		{"2634123456", false},
		{"+0123456789", false},
		{"+123", false},
		{"+1234567890123456", false},
		{"+549263ABC3456", false},
		{"+", false},
	}

	for _, caso := range casos {
		_, err := NormalizarTelefono(caso.entrada)

		if (err == nil) != caso.valido {
			t.Fatalf(
				"resultado incorrecto para %q",
				caso.entrada,
			)
		}
	}
}

func TestValidarRegistroPasswordComun(t *testing.T) {
	for _, password := range []string{
		"12345678",
		"password",
		"PASSWORD123",
		"convocados123",
		"aaaaaaaa",
	} {
		params := registroValidoPrueba()
		params.Password = password

		_, err := ValidarRegistro(params, time.Now())

		var validacion ErroresValidacion

		if !errors.As(err, &validacion) {
			t.Fatal("debe rechazarse la contrasena comun")
		}

		if _, existe := validacion["password"]; !existe {
			t.Fatal("falta el error de contrasena")
		}
	}
}
