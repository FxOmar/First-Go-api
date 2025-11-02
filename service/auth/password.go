package auth

import "golang.org/x/crypto/bcrypt"

func HashPassword(passwprd string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(passwprd), bcrypt.DefaultCost)

	if err != nil {
		return "", err
	}

	return string(hash), nil
}
