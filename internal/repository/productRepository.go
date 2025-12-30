package repository

import (
	"context"
	"ecommerce/internal/database"
	"ecommerce/internal/models"

	"github.com/jackc/pgx/v5"
)

func UpdateTheStock(prodId int, quantity int) error {
	_, err := database.DBconn.Exec(context.Background(), `
		UPDATE PRODUCTS
		SET STOCK = STOCK - $1
		WHERE ID = $2	
	`, quantity, prodId)



	if err != nil {
		return err
	}

	return nil
}

func InsertNewProductIntoDB(product models.Products) error {
	_, err := database.DBconn.Exec(context.Background(), `
			INSERT INTO PRODUCTS(NAME, PRICE, STOCK, DESCRIPTION)
			VALUES($1, $2, $3, $4)		
	`, product.Name, product.Price, product.Stock, product.Description)



	if err != nil {
		return err
	}

	return nil
}

func GetProductDetails(prodId int) (models.Products, error) {
	var product models.Products
	err := database.DBconn.QueryRow(context.Background(), `
		SELECT * FROM PRODUCTS
		WHERE ID = $1		
	`, prodId).Scan(&product.Id, &product.Name, &product.Price, &product.Stock, &product.Description)



	if err != nil {
		return product, err
	}

	return product, nil
}

func UpdateTheProduct(productAfter models.Products) error {
	_, err := database.DBconn.Exec(context.Background(), `
		UPDATE PRODUCTS
		SET NAME = $1, PRICE = $2, STOCK = $3, DESCRIPTION =$4		
		WHERE ID = $5
	`, productAfter.Name, productAfter.Price, productAfter.Stock, productAfter.Description, productAfter.Id)



	if err != nil {
		return err
	}

	return nil
}

func DeleteTheProductFromDB(prodId int) error {

	trnx, err := database.DBconn.Begin(context.Background())

	if err != nil{
		return err
	}

	_, err = trnx.Exec(context.Background(), `
		DELETE FROM CART_ITEMS
		WHERE PRODUCT_ID = $1	
	`, prodId)
	if err != nil{
		return err
	}

	_, err = trnx.Exec(context.Background(), `
		DELETE FROM PRODUCTS
		WHERE ID = $1		
	`, prodId)
	if err != nil{
		return err
	}

	err = trnx.Commit(context.Background())
	if err != nil{
		return err
	}

	return nil
}

func GetAllProductsDetails() (pgx.Rows, error) {

	rows, err := database.DBconn.Query(context.Background(), `
		SELECT * FROM PRODUCTS		
	`)



	if err != nil {
		return nil, err
	}

	return rows, nil

}

func GetTheQuantityOfProduct(prodId int) (int, error) {

	var quantity int

	err := database.DBconn.QueryRow(context.Background(), `
		SELECT STOCK FROM PRODUCTS
		WHERE ID = $1	
	`, prodId).Scan(&quantity)
	if err!= nil {
		return 0, err
	}

	return quantity, nil

}