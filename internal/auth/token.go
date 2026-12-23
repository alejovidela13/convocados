package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

const (
	tokenBytes    = 32
	tokenLongitud = 43
)

var ErrTokenInvalido = errors.New(
	"formato de token invalido",
)

// GenerarToken devuelve un token aleatorio y su hash.
//
// El token original se entrega al usuario.
// Solamente el hash debe almacenarse en MySQL.
func GenerarToken() (string, [32]byte, error) {
	var datos [tokenBytes]byte

	if _, err := rand.Read(datos[:]); err != nil {
		return "", [32]byte{}, fmt.Errorf(
			"generar token: %w", err,
		)
	}

	token := base64.RawURLEncoding.EncodeToString(
		datos[:],
	)

	hash := sha256.Sum256([]byte(token))

	return token, hash, nil
}

// HashToken valida el formato y calcula el hash
// de un token recibido.
func HashToken(token string) ([32]byte, error) {
	if len(token) != tokenLongitud {
		return [32]byte{}, ErrTokenInvalido
	}

	datos, err := base64.RawURLEncoding.Strict().
		DecodeString(token)

	if err != nil || len(datos) != tokenBytes {
		return [32]byte{}, ErrTokenInvalido
	}

	if base64.RawURLEncoding.EncodeToString(datos) != token {
		return [32]byte{}, ErrTokenInvalido
	}

	return sha256.Sum256([]byte(token)), nil
}
