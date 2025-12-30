package repository

import (
	"context"
	"ecommerce/internal/cuserrors"
	"ecommerce/internal/database"
)

func FetchingRoleFromDB(email string) (string, error) {
	var role string

	err := database.DBconn.QueryRow(context.Background(), `
	SELECT ROLE::text FROM USERS
	WHERE EMAIL = $1
	`, email).Scan(&role)
	

	if err != nil {
		return "", err
	}
	return role, nil

}

func FetchEmailFromDb(userId int) (string, error) {
	var email string

	err := database.DBconn.QueryRow(context.Background(), `
		SELECT EMAIL FROM USERS
		WHERE ID = $1
	`, userId).Scan(&email)
	if err != nil{
		return "", err
	}

	return email, nil
}

func EmailExistsInDb(email string) (bool, error) {

	var UserExists int

	err := database.DBconn.QueryRow(context.Background(), `
		SELECT ID FROM USERS
		WHERE EMAIL = $1	
	`, email).Scan(&UserExists)
	

	if err == cuserrors.ErrNoRows {
		return false, err
	}

	if UserExists == 0 {
		return false, nil
	} else {
		return true, nil
	}
}

func FetchUserIDFromDB(email string) (int, error) {

	var userId int
	err := database.DBconn.QueryRow(context.Background(), `
		SELECT ID FROM USERS
		WHERE EMAIL = $1	
	`, email).Scan(&userId)


	if err != nil {
		return 0, err
	}

	return userId, nil
}

func FetchHashedPasswordFromDB(email string) (string, error) {

	var hashedPasswordFromDB string

	err := database.DBconn.QueryRow(context.Background(), `
		SELECT PASSWORD_HASHED FROM USERS
		WHERE EMAIL = $1	
	`, email).Scan(&hashedPasswordFromDB)
	
	
	if err != nil {
		return "", err
	}
	
	return hashedPasswordFromDB, nil

}