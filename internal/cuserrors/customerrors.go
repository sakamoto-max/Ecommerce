package cuserrors


import (
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrInvalidProductID = errors.New("invalid Product Id")
var ErrInvalidQuantity = errors.New("invalid Quantity")
var ErrEmailDoesNotExist = errors.New("email doesn't exist")
var ErrPasswordMisssing = errors.New("please enter the password")
var ErrInvalidPassword = errors.New("please enter a valid password")
var ErrProvideRequiredCredentials = errors.New("provide the required credentials")
var ErrEmailAlreadyExists = errors.New("email already registered")
var ErrNoRows = pgx.ErrNoRows
var ErrInvalidToken = errors.New("invalid token")
var ErrProvideReqProdIdOrQuant = errors.New("enter product Id or quantity")
var ErrProvideReqProdId = errors.New("enter product Id")

var ErrReqProductName = errors.New("give the product name")
var ErrReqProductPrice = errors.New("give the product price")
var ErrReqProductStock = errors.New("give the product stock")
var ErrReqProductDescription = errors.New("give the product description")
