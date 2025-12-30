package middleware

import (
	"ecommerce/internal/models"
	"errors"
	// "sync"

	// "honnef.co/go/tools/analysis/facts/nilness"
)

type CustomErrors struct {
	Errors []Errors `json:"errors"`
}

type Errors struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

var EmailReq = Errors{"email", "required"}
var PassReq = Errors{"password", "required"}
var NameReq = Errors{"name", "required"}
var RoleOptional = Errors{"role", "optional"}
var ProdIdReq = Errors{"prodId", "required"}
var ProdIdLessThanZero = Errors{"prodId", "need to be more than 0"}
var QuantityReq = Errors{"Quantity", "required"}
var QuantityOptional = Errors{"Quantity", "optional"}
var QuantityLessThanZero = Errors{"Quantity", "need to be more than 0"}
var NoErr = Errors{"", ""}

var AmountReq = Errors{"amount", "required"}
var AmountlessThanZero = Errors{"amount", "need to be more than zero"}
var ErrValidating = errors.New("some validation error occured")


func ValidateLoginMiddleware(email string, password string) (CustomErrors, error) {
	var errors CustomErrors

	switch {
	case email == "":
		errors.Errors = append(errors.Errors, EmailReq, PassReq)
	case email != "":
		switch{
		case password == "":
			errors.Errors = append(errors.Errors, PassReq)

			return errors, ErrValidating
		// case password != "":
		// 	errors.Errors = append(errors.Errors, NoErr)
		}
	}
	return errors, nil
}

func ValidateSignUpMiddleware(user models.User) (CustomErrors, error) {

	var errors CustomErrors

	switch{

	case user.Name == "" && user.Email == "" && user.Password == "" && user.Role == "" :
		errors.Errors = append(errors.Errors, NameReq, EmailReq, PassReq, RoleOptional)
		return errors, ErrValidating

	case user.Name == "" || user.Email == "" || user.Password == "":

		if user.Name == "" {
			errors.Errors = append(errors.Errors, NameReq)
		}
		
		if user.Email == "" {
			errors.Errors = append(errors.Errors, EmailReq)
		}
		
		if user.Password == "" {
			errors.Errors = append(errors.Errors, PassReq)
		}

		return errors, ErrValidating

	default :
		return errors, nil
	}

}

func ValidateAddItemMiddleware(userDetails models.DetailsFetchedFromJWTAndRequest) (CustomErrors, error) {

	var errors CustomErrors 

	if userDetails.ProdId == 0 {
		errors.Errors = append(errors.Errors, ProdIdReq)

		if userDetails.Quantity == 0 {
			errors.Errors = append(errors.Errors, QuantityReq)
		}

		return errors, ErrValidating
	}

	if userDetails.ProdId <= 0 {
		errors.Errors = append(errors.Errors, ProdIdLessThanZero)

		if userDetails.Quantity <= 0 {
			errors.Errors = append(errors.Errors, QuantityLessThanZero)
		}

		return errors, ErrValidating
	}

	
	if userDetails.ProdId > 0 {

		if userDetails.Quantity == 0 {
			errors.Errors = append(errors.Errors, QuantityReq)
			return errors, ErrValidating

		}else if userDetails.Quantity <= 0 {
			errors.Errors = append(errors.Errors, QuantityLessThanZero)	
			return  errors, ErrValidating
		}
	}

	return errors, nil
}

func ValidateDeleteItemMiddleware(userDetails models.DetailsFetchedFromJWTAndRequest) (CustomErrors, error) {

	var errors CustomErrors

	if userDetails.ProdId == 0{

		errors.Errors = append(errors.Errors, ProdIdReq, QuantityOptional)

		return errors, ErrValidating
	}

	if userDetails.ProdId < 0{
		errors.Errors = append(errors.Errors, ProdIdLessThanZero, QuantityOptional)
	}

	if userDetails.Quantity < 0 {
		errors.Errors = append(errors.Errors, QuantityLessThanZero)
		return errors, ErrValidating
	}

	return errors, nil

}

func ValidatePurchaseItems(amount models.CheckoutStruct) (CustomErrors, error) {

	var errors CustomErrors
	if amount.Amount < 0 {
		errors.Errors = append(errors.Errors, AmountlessThanZero)
		return errors, ErrValidating
	}else if amount.Amount == 0 {
		errors.Errors = append(errors.Errors, AmountReq)
		return errors, ErrValidating
	}
	
	return errors, nil
}