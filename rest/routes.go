package rest

import (
	"ecommerce/rest/handlers"
	"ecommerce/rest/middlewares"
	"fmt"
	"net/http"
)

func initRoutes(mux *http.ServeMux, loggerManager *middlewares.Manager) {

	testHandler := func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("I will Execute in the Last ")
	}

	mux.Handle(
		"GET /mushfiq",
		loggerManager.AddMiddleware(
			http.HandlerFunc(testHandler),
			middlewares.Extra,
		))
	mux.Handle(
		"GET /products",
		loggerManager.AddMiddleware(
			http.HandlerFunc(handlers.GetProducts),
			middlewares.Extra,
		))
	mux.Handle(
		"POST /products",
		loggerManager.AddMiddleware(
			http.HandlerFunc(handlers.CreateProducts),
		))
	mux.Handle(
		"GET /products/{productId}",
		loggerManager.AddMiddleware(
			http.HandlerFunc(handlers.GetProductByID),
		))
	mux.Handle(
		"PUT /products/{productId}", loggerManager.AddMiddleware(
			http.HandlerFunc(handlers.Update),
		))
	mux.Handle("DELETE /products/{productId}", 
		loggerManager.AddMiddleware(
		http.HandlerFunc(handlers.Delete),
	))

	mux.Handle("POST /users",
		loggerManager.AddMiddleware(
			http.HandlerFunc(handlers.CreateUser),
		))
	
	mux.Handle("POST /users/login",
		loggerManager.AddMiddleware(
			http.HandlerFunc(handlers.Login),
		))
}
