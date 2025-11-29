package hash

import (
	"golang.org/x/crypto/bcrypt"
)

func HashUserPassword(password string) (string, error) {

	HashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(HashPassword), nil

}

func CompareUserPassword(password, hashPassword string) error {

	if err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password)); err != nil {
		return err
	}

	return nil

}
