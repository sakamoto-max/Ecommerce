package loginhandler

import (
	"ecommerce/internal/middleware"
	"ecommerce/internal/models"
	signupservices "ecommerce/internal/service/signUpServices"
	"encoding/json"
	"fmt"
	"net/http"
)

// {
// 	"name" : "",
// 	"email" : "",
// 	"password" : "",
// 	"role" : "" // optional
// }

func SignUpHandler(w http.ResponseWriter, r *http.Request) {

	var user models.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		fmt.Printf("error occured while decoding the json : %v\n", err)
	} 

	response, err := middleware.ValidateSignUpMiddleware(user)
	
	if err != nil {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)

	}else {
		err = signupservices.SignUpService(user)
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
				"message": "user Created successfully",
			}

			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(response)

		}
	}

}
