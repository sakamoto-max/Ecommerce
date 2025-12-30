package utils

import (

	"ecommerce/internal/models"
	"encoding/json"
	"ecommerce/internal/config"
	"gopkg.in/mail.v2"
	
)



func SendEmail(toEmail string, cartItems []models.CartItems) (bool, error) {
	
	from := config.Config.FROMEMAIL
	password := config.Config.FROMEMAILPASSWORD

	
	jsonDataInBytes, err := json.MarshalIndent(cartItems, "", "  ")
	if err != nil{
		return false, err
	}
	
	m := mail.NewMessage()

	m.SetHeader("From", from)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Purchase Successfull")
	m.SetBody("text/plain", string(jsonDataInBytes))

	d := mail.NewDialer("smtp.gmail.com", 587, from, password)
	d.StartTLSPolicy = mail.MandatoryStartTLS

	err = d.DialAndSend(m)
	if err != nil{
		return false, err
	}
	
	return true, nil
}

