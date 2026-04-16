package auth

import (
	"golang.org/x/crypto/bcrypt"
)

func GeneratePasswordHash(password string) (string, error) {
	bhash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost);
	return string(bhash), err;
}

func CheckPasswordAgainstHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(password), []byte(hash));
	return err == nil;
}
