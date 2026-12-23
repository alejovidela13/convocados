package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestGenerarToken(t *testing.T) {
	token, hash, err := GenerarToken()
	if err != nil {
		t.Fatal(err)
	}

	if len(token) != 43 {
		t.Fatal("longitud de token incorrecta")
	}

	if hash == ([32]byte{}) {
		t.Fatal("el hash no debe estar vacio")
	}

	calculado, err := HashToken(token)
	if err != nil {
		t.Fatal(err)
	}

	if calculado != hash {
		t.Fatal("los hashes deben coincidir")
	}
}

func TestGenerarTokensDiferentes(t *testing.T) {
	tokens := make(map[string]bool)
	hashes := make(map[[32]byte]bool)

	for i := 0; i < 100; i++ {
		token, hash, err := GenerarToken()
		if err != nil {
			t.Fatal(err)
		}

		if tokens[token] || hashes[hash] {
			t.Fatal("token o hash duplicado")
		}

		tokens[token] = true
		hashes[hash] = true
	}
}

func TestHashTokenInvalido(t *testing.T) {
	casos := []string{
		"",
		"token-corto",
		strings.Repeat("a", 42),
		strings.Repeat("a", 44),
		strings.Repeat("!", 43),
		strings.Repeat("A", 42) + "B",
	}

	for i, token := range casos {
		_, err := HashToken(token)

		if !errors.Is(err, ErrTokenInvalido) {
			t.Fatalf("token invalido aceptado en caso %d", i)
		}
	}
}

func TestHashTokenDeterminista(t *testing.T) {
	token, original, err := GenerarToken()
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 10; i++ {
		hash, err := HashToken(token)
		if err != nil {
			t.Fatal(err)
		}

		if hash != original {
			t.Fatal("el hash debe ser determinista")
		}
	}
}
