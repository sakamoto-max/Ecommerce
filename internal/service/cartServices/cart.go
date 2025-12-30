package cartservices

import (
	"ecommerce/internal/models"
	"ecommerce/internal/repository"
	"ecommerce/internal/utils"
	"errors"
	"fmt"
)

var (
	ErrNotEnoughStock = errors.New("the stock of the product is less")
	ErrAmountIsLess = errors.New("the amount you entered is less than the cart value")
	ErrAmountIsMore = errors.New("the amount you entered is more than the cart value")
	ErrSendingEmail = errors.New("error sending the email")
	ErrEmailNotSent = errors.New("email not sent")
	ErrSomeError = errors.New("some errorrrrrrrr")
)

func AddItem(userDetails models.DetailsFetchedFromJWTAndRequest) error {

	cartId, err := repository.FetchCartId(userDetails.UserId)
	if err != nil{
		return err
	}

	prodExistsinCart := repository.ProdExistsinCart(userDetails.ProdId, cartId)
	if prodExistsinCart {
		err := repository.IncreaseTheQuantity(userDetails.Quantity, userDetails.ProdId, cartId)

		if err != nil {
			return err
		}

		} else {
			err := repository.InsertProducttoCart(userDetails.CartId, userDetails.ProdId, userDetails.Quantity)

			if err != nil {
				return err
			}
	}
	return nil
}


func DeleteItemsFromCart(userDetails models.DetailsFetchedFromJWTAndRequest) error {

	cartId, err := repository.FetchCartId(userDetails.UserId)
	if err != nil{
		return err
	}
	
	switch {
	case userDetails.Quantity == 0:
		err := repository.DeleteProductFromCart(userDetails.ProdId, cartId)
		if err != nil {
			return err
		}
	case userDetails.Quantity > 0:
		err := repository.ReduceQuantityOfProductFromCart(userDetails.Quantity, userDetails.ProdId, cartId)
		if err != nil {
			fmt.Printf("error occured : %v", err)
			return err
		}	
	}

	return nil
}

func GetAllItemsInCart(userId int) ([]models.CartItems, int, error) {
	rowsFromDB, err := repository.GetItemsInDB(userId)
	if err != nil {
		return nil, 0, err
	}

	defer rowsFromDB.Close()

	var cartItems []models.CartItems
	var prodName string
	var quantity int
	var price int
	var totalPrice int

	for rowsFromDB.Next() {
		err := rowsFromDB.Scan(&prodName, &quantity, &price)

		if err != nil {
			return nil, 0, err
		}

		temp := models.CartItems{ProductName: prodName, Quantity: quantity}
		cartItems = append(cartItems, temp)
		totalPrice += price
	}

	return cartItems, totalPrice, nil

}

func InititalizeCart(userId int) error {

	exists, err := repository.CartExists(userId)
	if err != nil {
		return err
	}
	if !exists {
		err := repository.CreateCart(userId)
		if err != nil {
			return err
		}
	} else {
		return nil
	}

	return nil
}

func CheckoutService(AmountStruct models.CheckoutStruct) (bool,bool,error) {
	//                                                   purchase successfull/email sent/err
	totalCartPrice, err := repository.GetTotalCartValue(AmountStruct.Id)
	if err != nil{
		return false, false, err
	}

	if AmountStruct.Amount == totalCartPrice{
		// delete items from cart


		toEmail, err := repository.FetchEmailFromDb(AmountStruct.Id)
		if err != nil{
			return true,false, err
		}
	
		cartitems, _, err := GetAllItemsInCart(AmountStruct.Id)
		if err != nil {
			return true,false, err
		}

		err = repository.DelFromCartAfterPurchase(AmountStruct.Id)
		if err != nil{
			return true, false, err
		}
			
	
		ok, err := utils.SendEmail(toEmail, cartitems)
	
		if !ok{
			return true,false, err
		}else{
			return true, true, nil
		}
	}

	return false,false, nil
}
