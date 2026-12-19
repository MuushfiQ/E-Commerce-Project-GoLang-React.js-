package product

import (
	"ecommerce/rest/middlewares"
	"fmt"
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, loggerManager *middlewares.Manager) {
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
			http.HandlerFunc(h.GetProducts),
			middlewares.Extra,
		))
	mux.Handle(
		"POST /products",
		loggerManager.AddMiddleware(
			http.HandlerFunc(h.CreateProducts),
			h.middleware.AuthenticationJwt,
		))
	mux.Handle(
		"GET /products/{productId}",
		loggerManager.AddMiddleware(
			http.HandlerFunc(h.GetProductByID),
		))
	mux.Handle(
		"PUT /products/{productId}", loggerManager.AddMiddleware(
			http.HandlerFunc(h.Update),
		))
	mux.Handle("DELETE /products/{productId}",
		loggerManager.AddMiddleware(
			http.HandlerFunc(h.Delete),
		))
}
