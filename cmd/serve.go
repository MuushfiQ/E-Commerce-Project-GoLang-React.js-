package cmd

import (
	"ecommerce/config"
	"ecommerce/database"
	"ecommerce/rest"
	"ecommerce/rest/handlers/product"
	"ecommerce/rest/handlers/reviews"
	"ecommerce/rest/handlers/user"
	"ecommerce/rest/middlewares"
)

func Serve() {
	database.ProductsHandler()
	cnf := config.GetConfig()

	middlewares := middlewares.ConfigMiddlewares(cnf)

	productHandler := product.NewHandler(middlewares)
	userHandler := user.NewHandler(cnf)
	getReviews := reviews.NewHandler()

	server := rest.NewServer(cnf, productHandler, userHandler, getReviews)
	server.Start()
}
