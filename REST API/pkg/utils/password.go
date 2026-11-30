package utils

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

func VerifyPassword(password, encodedHash string) error {
	parts := strings.Split(encodedHash, ".")
	if len(parts) != 2 {
		return ErrorHandler(errors.New("invalid encode hash format"), "internal server error")
		// http.Error(w, "invalid encode hash format", http.StatusForbidden)
		// return true
	}

	saltBase64 := parts[0]
	hashedPasswordBase64 := parts[1]

	salt, err := base64.StdEncoding.DecodeString(saltBase64)
	if err != nil {
		return ErrorHandler(err, "internal server error")
	}

	hashedPass, err := base64.StdEncoding.DecodeString(hashedPasswordBase64)
	if err != nil {
		return ErrorHandler(err, "internal server errord")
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
		return ErrorHandler(errors.New("incorrect password"), "incorrect password")
	}

	if subtle.ConstantTimeCompare(hash, hashedPass) == 1 {
		return nil
	}

	return ErrorHandler(errors.New("incorrect password"), "incorrect password")
}

func HashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrorHandler(
			errors.New("please enter password"),
			"please enter password",
		)
	}

	salt := make([]byte, 16)

	_, err := rand.Read(salt)
	if err != nil {
		return "", ErrorHandler(
			err,
			"failed to generate salt",
		)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		1,
		64*1024,
		4,
		32,
	)

	saltBase64 := base64.StdEncoding.EncodeToString(salt)
	hashBase64 := base64.StdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf("%s.%s", saltBase64, hashBase64)
	return encodedHash, nil
}
