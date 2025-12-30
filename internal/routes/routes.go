package routes

import (
	carthandler "ecommerce/internal/handler/carthandlers"
	producthandler "ecommerce/internal/handler/producthandlers"
	"ecommerce/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func CartRoutes() chi.Router {
	r := chi.NewRouter()

	cartHandler := carthandler.CartHandlers{}

	r.With(middleware.JwtMiddleware).Get("/items", cartHandler.GetAllItemsInCart)
	// r.Get("/items/{id}", carthandler.GetItemFromCart)
	r.With(middleware.JwtMiddleware).Post("/checkout", cartHandler.PurchaseItemsInCart)
	r.With(middleware.JwtMiddleware).Post("/items", cartHandler.AddItemsToCart)
	r.With(middleware.JwtMiddleware).Delete("/items", cartHandler.DeleteCartInItems)
	
	return r
}

func ProductRoutes() chi.Router {
	r := chi.NewRouter()

	productHandler := producthandler.ProductHandlers{}

	r.Get("/{id}", productHandler.GetProduct)
	r.Get("/", productHandler.GetProducts)
	r.With(middleware.JwtMiddleware).With(middleware.AdminRoleMiddleware).Delete("/{id}", productHandler.DeleteProduct)
	r.With(middleware.JwtMiddleware).With(middleware.AdminRoleMiddleware).Post("/", productHandler.PostProduct)
	r.With(middleware.JwtMiddleware).With(middleware.AdminRoleMiddleware).Put("/{id}", productHandler.PutProduct)

	return r
}



