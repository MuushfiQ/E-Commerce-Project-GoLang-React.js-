package middlewares

import (
	//"fmt"
	"log"
	"net/http"
)

type middleware func(http.Handler) http.Handler

type Manager struct {
	globalMiddleware []middleware
}

func NewManager() *Manager {
	return &Manager{
		globalMiddleware: make([]middleware, 0),
	}
}

func (m *Manager) Use(middlewares ...middleware) {
	m.globalMiddleware = append(m.globalMiddleware, middlewares...)
}

func (m *Manager) AddMiddleware(next http.Handler, middlewares ...middleware) http.Handler {
	n := next

	// for i := len(middlewares) - 1; i >= 0; i-- {
	// 	 n = middlewares[i](n)
	// 	 //m.Middlewares = append(m.Middlewares, handler)
	// }

	for _, ExecuteMiddlewares := range middlewares {
		n = ExecuteMiddlewares(n)
		log.Println("TEST OUTPUT :", len(middlewares)) //-----------First time Test Output :1 because app middlewares.Extra is added in the first time
	}
	// n = Hudai(Loggers(http.HandlerFunc(GetProductsHandler)))
	return n
}
func (m *Manager) WrapMux(handler http.Handler) http.Handler {
	h := handler
	

	for _, middleware := range m.globalMiddleware {
		h = middleware(h)
		log.Println("WrapperMUXX ----- OUTPUT :", len(m.globalMiddleware),h)
	}
	// h = loggers(cors(preflight(mux)))
	return h
}
