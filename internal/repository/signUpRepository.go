package repository

import (
	"context"
	"ecommerce/internal/database"
	"ecommerce/internal/models"
)

func CreateUser(user models.User, hashedPassword string) (error)  {
	_,err := database.DBconn.Exec(context.Background(), `
		INSERT INTO USERS(NAME, EMAIL, PASSWORD_HASHED, CREATED_AT, ROLE)
		VALUES($1, $2, $3, CURRENT_TIME, $4)	
	`, user.Name, user.Email, hashedPassword, user.Role)


	
	if err != nil{
		return err
	}
	return nil
}