package loginservices

import (
	"ecommerce/internal/auth"
	"ecommerce/internal/cuserrors"
	"ecommerce/internal/models"
	"ecommerce/internal/repository"
	cartservices "ecommerce/internal/service/cartServices"
	// "ecommerce/internal/utils"
)

func LoginService(user models.User) (string, error) {

	emailExists, err := repository.EmailExistsInDb(user.Email)
	if err != nil {
		return "", err
	}

	if emailExists {

		role, err := repository.FetchingRoleFromDB(user.Email)
		if err != nil {
			return "", err
		}
		user.Role = role

		userId, err := repository.FetchUserIDFromDB(user.Email)
		if err != nil {
			return "", err
		}
		user.Id = userId

		passwordMatches, err := CompareThePassword(user.Email, user.Password)
		if err != nil {
			return "", err
		}

		if passwordMatches {

			token, err := auth.GenerateAccessToken(user.Id, user.Email, user.Role)
			if err != nil {
				return "", err
			}

			err = cartservices.InititalizeCart(user.Id)
			if err != nil {
				return "", err
			}

			return token, nil

		} else {
			return "", cuserrors.ErrInvalidPassword
		}

	} else {
		return "", cuserrors.ErrEmailDoesNotExist
	}
}

func LogOutService() {}
