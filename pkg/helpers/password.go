package helpers

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func EncryptString(password string) (string, error) {
	encryptedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		return "", fmt.Errorf("generate password: %w", err)
	}

	return string(encryptedBytes), nil
}
