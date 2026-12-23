package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestHashPasswordYVerificacion(t *testing.T) {
	password := "Contrasena-Prueba-2026!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == password || len(hash) > 255 {
		t.Fatal("hash incorrecto")
	}

	coincide, err := VerificarPassword(password, hash)
	if err != nil || !coincide {
		t.Fatalf("la contrasena deberia coincidir: %v", err)
	}

	coincide, err = VerificarPassword(
		"contrasena-incorrecta", hash,
	)
	if err != nil || coincide {
		t.Fatal("la contrasena incorrecta debe rechazarse")
	}
}

func TestHashPasswordSaltAleatorio(t *testing.T) {
	password := "Contrasena-Prueba-2026!"

	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash1 == hash2 {
		t.Fatal("los hashes deben ser diferentes")
	}

	for _, hash := range []string{hash1, hash2} {
		coincide, err := VerificarPassword(password, hash)
		if err != nil || !coincide {
			t.Fatal("ambos hashes deben ser validos")
		}
	}
}

func TestValidarLongitudPassword(t *testing.T) {
	casos := []struct {
		password string
		valida   bool
	}{
		{"", false},
		{"1234567", false},
		{"12345678", true},
		{"áéíóúñüa", true},
		{strings.Repeat("a", 1024), true},
		{strings.Repeat("a", 1025), false},
		{string([]byte{0xff, 0xfe}), false},
	}

	for i, caso := range casos {
		err := ValidarLongitudPassword(caso.password)

		if (err == nil) != caso.valida {
			t.Fatalf("resultado incorrecto en caso %d", i)
		}
	}
}

func TestHashPasswordInvalida(t *testing.T) {
	_, err := HashPassword("123")

	if !errors.Is(err, ErrPasswordInvalida) {
		t.Fatalf("se esperaba ErrPasswordInvalida: %v", err)
	}
}

func TestVerificarHashInvalido(t *testing.T) {
	casos := []string{
		"",
		"texto-plano",
		"$argon2i$v=19$m=65536,t=3,p=1$abc$abc",
		"$argon2id$v=99$m=65536,t=3,p=1$abc$abc",
		"$argon2id$v=19$m=999999999,t=3,p=1$abc$abc",
		"$argon2id$v=19$m=65536,t=3,p=1$abc$abc",
		strings.Repeat("a", 256),
	}

	for i, hash := range casos {
		coincide, err := VerificarPassword(
			"Contrasena-Prueba-2026!", hash,
		)

		if coincide || !errors.Is(err, ErrHashInvalido) {
			t.Fatalf("hash invalido aceptado en caso %d", i)
		}
	}
}

func TestVerificarPasswordExcesiva(t *testing.T) {
	coincide, err := VerificarPassword(
		strings.Repeat("a", 1025),
		"hash-prueba",
	)

	if err != nil || coincide {
		t.Fatal("debe rechazarse una contrasena excesiva")
	}
}
