package producthandler

import (
	"ecommerce/internal/models"
	"ecommerce/internal/service/productServices"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type ProductHandlers struct{}

func (p ProductHandlers) GetProduct(w http.ResponseWriter, r *http.Request) {

	idInString := r.PathValue("id")

	productFromDB, err := productservices.GetProductFromDB(idInString)

	if err != nil {
		response := map[string]string{
			"message": "error occured",
		}

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
	} else {

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(productFromDB)
	}

}

func (p ProductHandlers) DeleteProduct(w http.ResponseWriter, r *http.Request) {

	prodIdInString := r.PathValue("id")



	err := productservices.DeleteAProductFromDB(prodIdInString)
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
			"message": "product deleted succesfully",
		}

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}

}

func (p ProductHandlers) GetProducts(w http.ResponseWriter, r *http.Request) {

	productsFromDB, err := productservices.GetProductsFromDB()
	if err != nil {
		fmt.Printf("error occured : %v\n", err)
		response := map[string]string{
			"message": "error occured",
		}

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
	} else {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(productsFromDB)
	}

}

// {
// 	"name" : "",
// 	"description" : "",
// 	"stock" : "", 
// 	"price" : ""
// }

func (p ProductHandlers) PostProduct(w http.ResponseWriter, r *http.Request) {

	var product models.Products

	json.NewDecoder(r.Body).Decode(&product)

	err := productservices.AddANewProductToDb(product)

	if err != nil {
		fmt.Printf("error occured : %v", err)
		response := map[string]any{
			"message": "error occured",
		}

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)

	} else {
		response := map[string]string{
			"message": "succesfully inserted",
		}

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(response)
	}

}

// {
// 	"name" : "",
// 	"description" : "",
// 	"stock" : "", 
// 	"price" : ""
// }

func (p ProductHandlers) PutProduct(w http.ResponseWriter, r *http.Request) {

	prodId := r.PathValue("id")

	prodIdInt, e := strconv.Atoi(prodId)
	if e != nil {
		fmt.Printf("error while converting prod id from string to int : %v", e)
	}

	var productAfter models.Products

	json.NewDecoder(r.Body).Decode(&productAfter)

	err := productservices.UpdateAProductInDB(prodIdInt, productAfter)
	if err != nil {

		fmt.Printf("error occured : %v", err)
		response := map[string]string{
			"message": "error occured",
		}

		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
	} else {

		response := map[string]string{
			"message": "product updated successfully",
		}
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}

}

