package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	passwordMemory      uint32 = 64 * 1024
	passwordIterations  uint32 = 3
	passwordParallelism uint8  = 1
	passwordSaltLength         = 16
	passwordKeyLength   uint32 = 32

	passwordMinLength = 8
	passwordMaxBytes  = 1024
)

var (
	ErrPasswordInvalida = errors.New(
		"la contrasena no cumple los requisitos",
	)

	ErrHashInvalido = errors.New(
		"formato de hash invalido o no soportado",
	)
)

// ValidarLongitudPassword comprueba los limites basicos.
// La deteccion de contrasenas inseguras se complementara
// con las validaciones del servicio de registro.
func ValidarLongitudPassword(password string) error {
	if !utf8.ValidString(password) ||
		len(password) > passwordMaxBytes ||
		utf8.RuneCountInString(password) < passwordMinLength {

		return ErrPasswordInvalida
	}

	return nil
}

// HashPassword genera un hash Argon2id con salt aleatorio.
func HashPassword(password string) (string, error) {
	if err := ValidarLongitudPassword(password); err != nil {
		return "", err
	}

	salt := make([]byte, passwordSaltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generar salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		passwordIterations,
		passwordMemory,
		passwordParallelism,
		passwordKeyLength,
	)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		passwordMemory,
		passwordIterations,
		passwordParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// VerificarPassword compara una contrasena con su hash.
// Solo acepta los parametros actualmente soportados.
func VerificarPassword(
	password string,
	hashCodificado string,
) (bool, error) {

	if len(password) > passwordMaxBytes ||
		!utf8.ValidString(password) {
		return false, nil
	}

	if len(hashCodificado) > 255 {
		return false, ErrHashInvalido
	}

	partes := strings.Split(hashCodificado, "$")

	if len(partes) != 6 ||
		partes[0] != "" ||
		partes[1] != "argon2id" {
		return false, ErrHashInvalido
	}

	versionEsperada := fmt.Sprintf(
		"v=%d", argon2.Version,
	)

	parametrosEsperados := fmt.Sprintf(
		"m=%d,t=%d,p=%d",
		passwordMemory,
		passwordIterations,
		passwordParallelism,
	)

	if partes[2] != versionEsperada ||
		partes[3] != parametrosEsperados {
		return false, ErrHashInvalido
	}

	salt, err := base64.RawStdEncoding.Strict().
		DecodeString(partes[4])

	if err != nil || len(salt) != passwordSaltLength {
		return false, ErrHashInvalido
	}

	hashEsperado, err := base64.RawStdEncoding.Strict().
		DecodeString(partes[5])

	if err != nil ||
		len(hashEsperado) != int(passwordKeyLength) {
		return false, ErrHashInvalido
	}

	hashCalculado := argon2.IDKey(
		[]byte(password),
		salt,
		passwordIterations,
		passwordMemory,
		passwordParallelism,
		passwordKeyLength,
	)

	coincide := subtle.ConstantTimeCompare(
		hashCalculado,
		hashEsperado,
	) == 1

	return coincide, nil
}
