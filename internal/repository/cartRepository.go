package repository

import (
	"context"
	"ecommerce/internal/database"
	"github.com/jackc/pgx/v5"
)

func IncreaseTheQuantity(quantity int, prodId int, cartId int) error {

	trnx, err := database.DBconn.Begin(context.Background())

	if err != nil {
		return err
	}

	_, err = trnx.Exec(context.Background(), `
		UPDATE CART_ITEMS
		SET QUANTITY = QUANTITY + $1
		WHERE PRODUCT_ID = $2 AND CART_ID = $3
	`, quantity, prodId, cartId)
	if err != nil {
		return err
	}

	_, err = trnx.Exec(context.Background(), `
		UPDATE PRODUCTS
		SET STOCK = STOCK - $1
		WHERE ID = $2;
	`, quantity, prodId)
	if err != nil {
		return err
	}

	err = trnx.Commit(context.Background())
	if err != nil {
		return err
	}

	return nil
}

func InsertProducttoCart(cartId int, productId int, quantity int) error {
	trxn, err := database.DBconn.Begin(context.Background())

	if err != nil {
		return err
	}

	_, err = trxn.Exec(context.Background(), `
		INSERT INTO CART_ITEMS(CART_ID, PRODUCT_ID, QUANTITY)
		VALUES($1, $2, $3);	
	`, cartId, productId, quantity)
	if err != nil {
		return err
	}
	_, err = trxn.Exec(context.Background(), `
		UPDATE PRODUCTS
		SET STOCK = STOCK - $1
		WHERE ID = $2;
	`, quantity, productId)
	if err != nil {
		return err
	}

	err = trxn.Commit(context.Background())
	if err != nil {
		return err
	}

	return nil
}

func ProdExistsinCart(prodId int, cartId int) bool {

	var quantity int

	database.DBconn.QueryRow(context.Background(), `
		SELECT quantity FROM CART_ITEMS
		WHERE product_id = $1 AND CART_ID = $2
	`, prodId, cartId).Scan(&quantity)



	if quantity == 0 {
		return false
	} else {
		return true
	}
}

func currentQunatityInCart(productId int, cartId int) (int, error) {
	var quantity int

	err := database.DBconn.QueryRow(context.Background(), `
		SELECT QUANTITY FROM CART_ITEMS
		WHERE PRODUCT_ID = $1 AND CART_ID = $2
	`, productId, cartId).Scan(&quantity)



	if err != nil{
		return quantity, err
	}

	return quantity, nil
}

func DeleteProductFromCart(productId int, cartId int) error {

	trnx, err := database.DBconn.Begin(context.Background())



	if err != nil {
		return err
	}

	_, err = trnx.Exec(context.Background(), `
		DELETE FROM CART_ITEMS
		WHERE PRODUCT_ID = $1 AND CART_ID = $2	
	`, productId, cartId)
	
	if err != nil {
		return err
	}

	currrentQuantity, err := currentQunatityInCart(productId, cartId)
	if err != nil{
		return err
	}

	_, err = trnx.Exec(context.Background(), `
		UPDATE PRODUCTS
		SET STOCK = STOCK + $1
		WHERE ID = $2
	`, currrentQuantity, productId)
	if err != nil {
		return err
	}

	trnx.Commit(context.Background())

	return nil

}

func ReduceQuantityOfProductFromCart(quantity int, productId int, cartId int) error {

	trnx, err := database.DBconn.Begin(context.Background())



	if err != nil {
		return err
	}

	_, err = trnx.Exec(context.Background(), `
		UPDATE CART_ITEMS
		SET QUANTITY = QUANTITY - $1
		WHERE PRODUCT_ID = $2 AND CART_ID = $3
	`, quantity, productId, cartId)
	if err != nil {
		return err
	}

	// newQuantity, err :=  currentQunatityInCart(productId, cartId)
	// if err != nil{
	// 	return err
	// }

	_, err = trnx.Exec(context.Background(), `
		UPDATE PRODUCTS
		SET STOCK = STOCK + $1
		WHERE ID = $2;	
	`, quantity, productId)
	if err != nil {
		return err
	}

	err = trnx.Commit(context.Background())
	if err != nil {
		return err
	}

	return nil

}

func GetItemsInDB(userId int) (pgx.Rows, error) {

	rows, err := database.DBconn.Query(context.Background(), `
		SELECT PRODUCTS.NAME, QUANTITY, (PRODUCTS.PRICE * QUANTITY) AS TOTAL_PRICE_FOR_EACH_PROD FROM CART_ITEMS
		INNER JOIN PRODUCTS
		ON PRODUCTS.ID = CART_ITEMS.PRODUCT_ID
		INNER JOIN CARTS
		ON CART_ITEMS.CART_ID = CARTS.ID
		WHERE CARTS.USER_ID = $1		
	`, userId)



	if err != nil {
		return nil, err
	}

	return rows, nil
}

func CartExists(userid int) (bool, error) {

	var exists int

	database.DBconn.QueryRow(context.Background(), `
		SELECT ID FROM CARTS
		WHERE USER_ID = $1	
	`, userid).Scan(&exists)



	if exists == 0 {
		return false, nil
	}

	return true, nil
}

func CreateCart(userId int) error {

	_, err := database.DBconn.Exec(context.Background(), `
		INSERT INTO CARTS(USER_ID)
		VALUES($1)		
	`, userId)



	if err != nil {
		return err
	}
	return nil
}

func FetchCartId(userId int) (int, error) {

	var cartId int

	err := database.DBconn.QueryRow(context.Background(), `
		SELECT ID FROM CARTS
		WHERE USER_ID = $1	
	`, userId).Scan(&cartId)


	if err != nil {
		return cartId, err
	}

	return cartId, nil
}

func GetTotalCartValue(userId int) (int, error) {

	var TotalCartPrice int

	err := database.DBconn.QueryRow(context.Background(), `
		SELECT SUM(PRODUCTS.PRICE * QUANTITY) AS TOTAL_PRICE FROM CART_ITEMS
	INNER JOIN PRODUCTS 
	ON CART_ITEMS.PRODUCT_ID = PRODUCTS.ID
	INNER JOIN CARTS
	ON CART_ITEMS.CART_ID = CARTS.ID
	WHERE USER_ID = $1;
	`, userId).Scan(&TotalCartPrice)

	if err != nil{
		return 0, err
	}

	return TotalCartPrice, nil
}

func GetProdIdsFromCart(userId int) ([]int ,error) {

	var productIds []int

	rows, err := database.DBconn.Query(context.Background(), `
		SELECT cart_items.product_id FROM CART_ITEMS
		INNER JOIN PRODUCTS 
		ON CART_ITEMS.PRODUCT_ID = PRODUCTS.ID
		INNER JOIN CARTS
		ON CART_ITEMS.CART_ID = CARTS.ID
		WHERE USER_ID = $1
		ORDER BY CART_ITEMS.PRODUCT_ID;
	`, userId)
	if err != nil{
		return productIds, err
	}

	defer rows.Close()

	var id int
	for rows.Next() {
		rows.Scan(&id)
		productIds = append(productIds, id)
	}
	return productIds, nil
}

func GetQuantityOfEachProdFromCart(userId int) ([]int, error) {
	var quantities []int
	rows, err := database.DBconn.Query(context.Background(), `
		SELECT cart_items.quantity FROM CART_ITEMS
		INNER JOIN PRODUCTS 
		ON CART_ITEMS.PRODUCT_ID = PRODUCTS.ID
		INNER JOIN CARTS
		ON CART_ITEMS.CART_ID = CARTS.ID
		WHERE USER_ID = $1
		ORDER BY CART_ITEMS.PRODUCT_ID;
	`, userId)

		if err != nil{
		return quantities, err
	}

	defer rows.Close()

	var quantity int

	for rows.Next() {
		rows.Scan(&quantity)
		quantities = append(quantities, quantity)
	}
	return quantities, nil
}

func DelFromCartAfterPurchase(userId int) error {
	_, err := database.DBconn.Exec(context.Background(), `
		DELETE FROM CART_ITEMS
		WHERE CART_ID IN (
		SELECT ID FROM CARTS
		WHERE USER_ID = $1)
	`, userId)
	if err != nil{
		return err
	}

	return nil
}