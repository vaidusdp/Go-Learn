package utils

import (
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"

	"golang.org/x/crypto/argon2"
)

func VerifyPassword(password, encodedHash string) error {
	parts := strings.Split(encodedHash, ".")
	if len(parts) != 2 {
		ErrorHandler(errors.New("invalid encode hash format"), "internal server error")
		// http.Error(w, "invalid encode hash format", http.StatusForbidden)
		// return true
	}

	saltBase64 := parts[0]
	hashedPasswordBase64 := parts[1]

	salt, err := base64.StdEncoding.DecodeString(saltBase64)
	if err != nil {
		ErrorHandler(err, "internal server error")
	}

	hashedPass, err := base64.StdEncoding.DecodeString(hashedPasswordBase64)
	if err != nil {
		ErrorHandler(err, "internal server errord")
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		1,
		64*1024,
		4,
		32,
	)

	if len(hash) != len(hashedPass) {
		ErrorHandler(errors.New("incorrect password"), "incorrect password")
	}

	if subtle.ConstantTimeCompare(hash, hashedPass) == 1 {
		return nil
	}

	return ErrorHandler(errors.New("incorrect password"), "incorrect password")
}
