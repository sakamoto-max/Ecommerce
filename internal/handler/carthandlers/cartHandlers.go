package carthandler

import (
	"ecommerce/internal/middleware"
	"ecommerce/internal/models"
	// "ecommerce/internal/repository"
	cartservices "ecommerce/internal/service/cartServices"
	"encoding/json"
	"fmt"
	"net/http"
)

type CartHandlers struct {
}

// {
// 	"product_id" : x,
// 	"quantity" : y
// }


func (c *CartHandlers) AddItemsToCart(w http.ResponseWriter, r *http.Request) {

	claims, ok := middleware.GetUserClaims(r.Context())
	if !ok {
		fmt.Printf("error")
		return
	}

	var userDetails models.DetailsFetchedFromJWTAndRequest

	userDetails.Email = claims.Email
	userDetails.UserId = claims.UserId
	userDetails.Role = claims.Role

	json.NewDecoder(r.Body).Decode(&userDetails)

	errors, err := middleware.ValidateAddItemMiddleware(userDetails)
	if err != nil {
		fmt.Println(err)
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errors)

	}else {
		err = cartservices.AddItem(userDetails)
	
		if err != nil {
			fmt.Printf("error occured : %v\n", err)
			response := map[string]string{
				"message": "error occured",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)
		} else {
	
			response := map[string]string{
				"message": "cart updated successfully",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}
	}

}

func (c *CartHandlers) DeleteCartInItems(w http.ResponseWriter, r *http.Request) {

	var userDetails models.DetailsFetchedFromJWTAndRequest

	claims, ok := middleware.GetUserClaims(r.Context())
	if !ok {
		fmt.Printf("error")
	}

	userDetails.Email = claims.Email
	userDetails.Role = claims.Role
	userDetails.UserId = claims.UserId

	err := json.NewDecoder(r.Body).Decode(&userDetails)
	if err != nil{
		fmt.Printf("error occured : %v", err)
	}

	errors, err := middleware.ValidateDeleteItemMiddleware(userDetails)
	if err != nil{
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errors)
	}else {

		err = cartservices.DeleteItemsFromCart(userDetails)
		if err != nil {
			fmt.Printf("error occured : %v\n", err)
			response := map[string]string{
				"message": "error occured",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)
		} else {
	
			response := map[string]string{
				"message": "successfully deleted",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
	
		}

	}



}

func (c *CartHandlers) GetAllItemsInCart(w http.ResponseWriter, r *http.Request) {

	var cartResponse models.CartResponse

	claims, ok := middleware.GetUserClaims(r.Context())
	if !ok {
		fmt.Printf("error")
	}

	cartResponse.UserId = claims.UserId

	cartItems, total_price, err := cartservices.GetAllItemsInCart(cartResponse.UserId)

	if err != nil {
		fmt.Printf("error occured : %v", err)
	}

	cartResponse.CartItems = cartItems
	if cartResponse.CartItems == nil {
		response := map[string]string{
			"message": "empty cart",
		}

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)

	} else {
		cartResponse.TotalCartPrice = total_price

		response := map[string]any{
			"user_id":          cartResponse.UserId,
			"cart_items":       cartResponse.CartItems,
			"total_cart_price": cartResponse.TotalCartPrice,
		}

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}

}

// func (c CartHandlers) GetItemFromCart(w http.ResponseWriter, r *http.Request) {}

func (c *CartHandlers) PurchaseItemsInCart(w http.ResponseWriter, r *http.Request) {

	var Amount models.CheckoutStruct

	claims, ok := middleware.GetUserClaims(r.Context())

	if !ok {
		fmt.Printf("error")
	}

	json.NewDecoder(r.Body).Decode(&Amount)

	errors, err := middleware.ValidatePurchaseItems(Amount)
	if err != nil{

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errors)
	}else {

		Amount.Id = claims.UserId
	
		purchaseok,emailok, err := cartservices.CheckoutService(Amount)
		if err != nil {
			fmt.Printf("error occured : %v\n", err)
		}
	
	
		if purchaseok && emailok {
			response := map[string]string{
				"message" : "purchase successfull and email sent",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}else if !purchaseok {
			reponse := map[string]string{
				"message": "purchase failed",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(reponse)
		}else if purchaseok && !emailok {
			response := map[string]string{
				"message" : "purchase successfull but email not sent",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}
	}

}
