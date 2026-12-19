package product

import "ecommerce/rest/middlewares"

type Handler struct {
	middleware *middlewares.Middlewares
}

func NewHandler(middleware *middlewares.Middlewares) *Handler {
	return &Handler{
		middleware: middleware,
	}
}
