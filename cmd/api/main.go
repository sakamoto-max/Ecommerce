package main

import (
	"ecommerce/internal/config"
	"ecommerce/internal/database"
	"ecommerce/internal/handler/loginhandlers"
	"ecommerce/internal/middleware"
	"ecommerce/internal/routes"
	// "encoding/json"
	"fmt"
	"net/http"
	// "net/smtp"
	// "strings"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	// fetches the data from env file
	config.InitializeConfig()
	// starts the database conn -> stores it in database.DBconn
	database.InitializeDBConn()

	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)

	r.Get("/healthz", loginhandler.IsAlive)

	r.Post("/login", loginhandler.LoginHandler)
	r.Post("/signup", loginhandler.SignUpHandler)
	// r.Post("/sendemail", EmailHandler)
	
	

	r.With(middleware.JwtMiddleware).Mount("/cart", routes.CartRoutes())
	r.With(middleware.JwtMiddleware).Mount("/product", routes.ProductRoutes())

	fmt.Printf("server is starting at %v\n", config.Config.Port)

	http.ListenAndServe(":"+config.Config.Port, r)

	// smtp.SendMail()
}

// type EmailStruct struct{
// 	To string `json:"to"`
// 	Subject string `json:"subject"`
// 	Body string `json:"body"`
// } 



// func EmailHandler(w http.ResponseWriter, r *http.Request) {
// 	var emailStruct EmailStruct

// 	json.NewDecoder(r.Body).Decode(&emailStruct)

// 	// emailStruct.To = "likithharshanchoppa@gmail.com"
// 	// emailStruct.Subject = "your purchase is successful"
// 	// emailStruct.Body = "thank you for shopping with us"

// 	to := strings.Split(emailStruct.To, ",")

// 	err := sendEmail(to, emailStruct.Subject, emailStruct.Body)
// 	if err != nil{
// 		response := map[string]string{
// 			"message" : "error occured while sending email",
// 		}

// 		w.Header().Set("Content-type", "application/json")
// 		w.WriteHeader(http.StatusBadRequest)
// 		json.NewEncoder(w).Encode(response)
// 	}else {
// 		response := map[string]string{
// 			"message" : "email successfully sent",
// 		}

// 		w.Header().Set("Content-type", "application/json")
// 		w.WriteHeader(http.StatusOK)
// 		json.NewEncoder(w).Encode(response)
		
// 	}

// }
