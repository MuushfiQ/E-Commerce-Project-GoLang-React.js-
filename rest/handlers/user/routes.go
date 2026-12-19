package user

import (
	"ecommerce/rest/middlewares"
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, loggerManager *middlewares.Manager) {
	mux.Handle("POST /users",
		loggerManager.AddMiddleware(
			http.HandlerFunc(h.CreateUser),
		))

	mux.Handle("POST /users/login",
		loggerManager.AddMiddleware(
			http.HandlerFunc(h.Login),
		))
}
