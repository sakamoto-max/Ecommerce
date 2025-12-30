package signupservices

import (
	// "ecommerce/internal/customerrors"
	"ecommerce/internal/cuserrors"
	"ecommerce/internal/models"
	"ecommerce/internal/repository"
	"ecommerce/internal/service/loginServices"
)

func SignUpService(user models.User) error {

	if user.Role == "" {
		user.Role = "user"
	}
	
	exists, _ := repository.EmailExistsInDb(user.Email)

	if !exists {
		hashedPass, err := loginservices.HashThePassword(user.Password)
		if err != nil {
			return err
		}

		err = repository.CreateUser(user, hashedPass)
		if err != nil {
			return err
		}
	} else {
		return cuserrors.ErrEmailAlreadyExists
	}

	return nil
}
