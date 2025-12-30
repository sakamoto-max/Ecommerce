package productservices

import (
	"ecommerce/internal/cuserrors"
	"ecommerce/internal/models"
	"ecommerce/internal/repository"
	"strconv"
)

func AddANewProductToDb(product models.Products) error {

	switch{
	case product.Name == "":
		return cuserrors.ErrReqProductName
	case product.Price == 0:
		return cuserrors.ErrReqProductPrice
	case product.Stock == 0:
		return cuserrors.ErrReqProductStock
	case product.Description == "":
		return cuserrors.ErrReqProductDescription
	}

	err := repository.InsertNewProductIntoDB(product)
	if err != nil {
		return err
	}
	return nil
}

func UpdateAProductInDB(prodId int, productAfter models.Products) error {

	productBefore, err := repository.GetProductDetails(prodId)
	if err != nil {
		return err
	}

	productAfter.Id = prodId

	if productAfter.Name == "" {
		productAfter.Name = productBefore.Name
	}

	if productAfter.Description == "" {
		productAfter.Description = productBefore.Description
	}

	if productAfter.Price == 0 {
		productAfter.Price = productBefore.Price
	}

	if productAfter.Stock == 0 {
		productAfter.Stock = productBefore.Stock
	}

	err = repository.UpdateTheProduct(productAfter)
	if err != nil{
		return err
	}

	return nil
}

func DeleteAProductFromDB(prodIdInString string) error {

	prodIdInt, err := strconv.Atoi(prodIdInString)
	if err != nil {
		return err
	}

	if prodIdInt == 0 {
		return  cuserrors.ErrProvideReqProdId
	}

	err = repository.DeleteTheProductFromDB(prodIdInt)
	if err != nil {
		return err
	}
	return nil
}

func GetProductFromDB(idInString string) (models.Products ,error) {

	var product models.Products

	idInInt, err := strconv.Atoi(idInString)
	if err != nil {
		return product, err
	}

	if idInInt == 0 {
		return product, cuserrors.ErrProvideReqProdId
	}

	product, err = repository.GetProductDetails(idInInt)

	if err != nil{
		return product, err
	}

	return product, nil

}

func GetProductsFromDB() ([]models.Products, error) {

	var productDetails []models.Products

	rows, err := repository.GetAllProductsDetails()
	if err != nil{
		return nil, err
	}

	defer rows.Close()

	var Id int
	var Name string
	var Price int
	var Stock int
	var Description string

	for rows.Next() {
		rows.Scan(&Id, &Name, &Price, &Stock, &Description)
		newProduct := models.Products{
			Id:          Id,
			Name:        Name,
			Price:       Price,
			Stock:       Stock,
			Description: Description,
		}
		productDetails = append(productDetails, newProduct)
	}	

	return productDetails, nil

}