package loginhandler

import (
	"ecommerce/internal/middleware"
	"ecommerce/internal/models"
	loginservices "ecommerce/internal/service/loginServices"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// {
// 	"email" : ,
// 	"password" :
// }

func LoginHandler(w http.ResponseWriter, r *http.Request) {

	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	
	if err != nil {
		fmt.Printf("error occured : %v\n", err)
	}

	resp, err := middleware.ValidateLoginMiddleware(user.Email, user.Password)

	if err != nil {
		w.Header().Set("Content-type", "applicatio/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(resp)
	}else {
		token, err := loginservices.LoginService(user)
		if err != nil {
			fmt.Printf("error occured : %v\n", err)
	
			response := map[string]string{
				"message": "error occured",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)
		} else {
			cookie := http.Cookie{
				Name:     "jwt",
				Value:    token,
				Secure:   true,
				HttpOnly: true,
				Expires:  time.Now().Add(time.Minute * 10),
			}
	
			http.SetCookie(w, &cookie)
	
			response := map[string]string{
				"message": "login successful",
			}
	
			w.Header().Set("Content-type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(response)
		}
	}



}

func IsAlive(w http.ResponseWriter, r *http.Request) {

	repsonse := map[string]string{
		"message": "web app is alive",
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(repsonse)

}
