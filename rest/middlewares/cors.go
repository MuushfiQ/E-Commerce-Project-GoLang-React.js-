package middlewares

import (
	"net/http"
)

func Cors(mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle CORS
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT,PATCH, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Mushfiq")
		w.Header().Set("Content-Type", "application/json")
		// Hanlde Preflight
		mux.ServeHTTP(w, r)
	})

}
