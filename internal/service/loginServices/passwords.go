package loginservices

import (
	"ecommerce/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

func HashThePassword(password string) (string, error) {
	hashPassByte, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	
	return string(hashPassByte), nil
}

func CompareThePassword(email string, password string) (bool, error) {

	hashedPassword, err := repository.FetchHashedPasswordFromDB(email)
	if err != nil {
		return false, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return false, nil
	}else {
		return true, nil
	}

}