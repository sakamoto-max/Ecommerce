package auth

import (
	"ecommerce/internal/config"
	"ecommerce/internal/cuserrors"
	"ecommerce/internal/models"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrTokenExpired = errors.New("jwt token is expired")
)

func GenerateAccessToken(userId int, email string, role string) (string, error) {

	newClaim := models.Claims{
		UserId: userId,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "ecommerce-api",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 5)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   strconv.Itoa(userId),
		},
	}
	// newClaimsforRefresh := models.Claims{
	// 	UserId: userId,
	// 	Email:  email,
	// 	Role:   role,
	// 	RegisteredClaims: jwt.RegisteredClaims{
	// 		Issuer:    "ecommerce-api",
	// 		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 48)),
	// 		IssuedAt:  jwt.NewNumericDate(time.Now()),
	// 		Subject:   strconv.Itoa(userId),
	// 	},
	// }

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaim)
	// refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaimsforRefresh)

	signedAcessToken, err := token.SignedString([]byte(config.Config.SecretKeyJwt))
	if err != nil {
		return "", err
	}

	return signedAcessToken,  nil
}

func GenerateRefreshToken() {}

func ValidateToken(tokenString string) (*models.Claims, error) {
	claims := &models.Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Config.SecretKeyJwt), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, cuserrors.ErrInvalidToken
	}

	// checking token expiry

	// expirationTime, err := token.Claims.GetExpirationTime()
	// if err != nil{
	// 	return nil, err
	// }

	// if expirationTime <= jwt.NewNumericDate(time.Now()) {
	// 	return nil, ErrTokenExpired
	// }

	// if token.Claims.GetExpirationTime() > time.Now(){
	// 	return claims, nil
	// }

	return claims, nil
}
