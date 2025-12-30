package helpers

import "ecommerce/internal/models"

// on success

// {
// 	"data" : "",
// 	"message" : "",
// 	"error" : null
// }

// on error

// {
// 	"data" : "null",
// 	"message" : "",
// 	"error" : "errorcode"
// }

// when a user logins
// {
// 	"data" : null,
// 	"message" : user/admin login successful,
// 	"error" : null
// }

type JsonResponse struct{
	Data models.Products `json:"data"`
	Message string `json:"message"`
	ErrorCode int `json:"error_code"`
}

func WriteResponse(JsonResponse) {}