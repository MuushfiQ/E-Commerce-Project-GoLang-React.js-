package reviews

import (
	"ecommerce/rest/middlewares"
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, loggerManager *middlewares.Manager){
	mux.Handle("GET /reviews",
		loggerManager.AddMiddleware(
			http.HandlerFunc(h.GetReviews),
		))
}