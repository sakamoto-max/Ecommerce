package models

import (
	"github.com/golang-jwt/jwt/v5"
)

type Products struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Price       int    `json:"price"`
	Stock       int    `json:"stock"`
	Description string `json:"description"`
}

type Claims struct {
	UserId int    `json:"id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type User struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"Role"`
}

type CartProduct struct {
	ProductId int `json:"product_id"`
	Quantity  int `json:"quantity"`
	CartId    int `json:"cart_id"`
}

type CartResponse struct {
	UserId         int         `json:"user_id"`
	CartItems      []CartItems `json:"cart_items"`
	TotalCartPrice int         `json:"total_cart_price"`
}

type CartItems struct {
	ProductName string
	Quantity    int
}

type DeleteCart struct {
	ProductId      int `json:"product_id"`
	ReduceQuantity int `json:"reduce_quantity"`
}

type DetailsFetchedFromJWTAndRequest struct {
	Email    string `json:"email"`
	Role     string `json:"role"`
	UserId   int    `json:"user_id"`
	CartId   int    `json:"cart_id"`
	ProdId   int    `json:"product_id"`
	Quantity int    `json:"quantity"`
}

type CheckoutStruct struct{
	Amount int `json:"amount"`
	Id int `json:"user_id"`
	ProductIds []int `json:"product_ids"`
	Quantity []int `json:"quantities"`
}