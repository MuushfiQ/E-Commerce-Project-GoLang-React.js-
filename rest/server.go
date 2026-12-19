package rest

import (
	//"ecommerce/global_router"
	//"ecommerce/handlers"
	"ecommerce/config"
	"ecommerce/rest/handlers/product"
	"ecommerce/rest/handlers/reviews"
	"ecommerce/rest/handlers/user"
	"ecommerce/rest/middlewares"
	"fmt"
	"net/http"
	"strconv"
)

type Server struct {
	cnf            config.Config
	productHandler *product.Handler
	userHandler    *user.Handler
	getReviews     *reviews.Handler
}

func NewServer(cnf config.Config, productHandler *product.Handler, userHandler *user.Handler, getReviews *reviews.Handler) *Server {
	return &Server{
		cnf:            cnf,
		productHandler: productHandler,
		userHandler:    userHandler,
		getReviews:     getReviews,
	}
}
func (s *Server) Start() {
	loggerManager := middlewares.NewManager()
	loggerManager.Use(
		middlewares.Preflight,
		middlewares.Cors,
		middlewares.Loggers,
	)

	mux := http.NewServeMux() // router
	wrappedMux := loggerManager.WrapMux(mux)

	s.productHandler.RegisterRoutes(mux, loggerManager)
	s.userHandler.RegisterRoutes(mux, loggerManager)
	s.getReviews.RegisterRoutes(mux, loggerManager)

	address := ": " + strconv.Itoa(s.cnf.HttpPort)
	fmt.Println("Server running on Port ", address)

	err := http.ListenAndServe(address, wrappedMux) //failed to start the server
	if err != nil {
		fmt.Println("Error Starting the server ", err)
	}
}

/*--------------------------------------------------------------------------------- START ------------------------------------------------------------------!!
!!--------------------------------------------------------------------------------- START ------------------------------------------------------------------!!

*** BASIC : http.NewServeMux returns -> http.ServeMux(which have the patterns array) -> Match Patterns with Requested Pattern
	Then calles its Receiver Function -> http.ServeHTTP :
		func (mux *http.ServeMux) ServeHTTP(w http.ResponseWriter, r *http.Request)

# When I do:
			http.ListenAndServe(":3001", mux)

# Internally, http.ListenAndServe calls:
			mux.ServeHTTP(w, r)  // For each incoming request

!!!---The ServeHTTP inside ServeMux does: ----!!!

1. Looks at the incoming request (METHOD + PATH)
2. Matches it against all registered patterns in the Patterns array
3. Finds the matching handler
4. Calls that handler's ServeHTTP

--------------------------------------------------------------------------------------------------
--------------------------------------------------------------------------------------------------
|
| 					POST /products Request arrives
|
| 						         ↓
| 					http.ListenAndServe calls:
| 					mux.ServeHTTP(w, r)
|
| 						         ↓
| 					Inside ServeMux.ServeHTTP(w, r):
| 					  - p = the ServeMux with all patterns [GET /products, POST /products, etc.]
| 					  - Matches r.Method (POST) + r.Path (/products) against p.patterns
| 					  - Finds matching handler (createProductsHandler wrapped in HandlerFunc)
|
| 						         ↓
| 					Calls: handler.ServeHTTP(w, r)
| [[[ Here, handler => createProduct because we TYPE CASTED it with HandlerFunc(createProduct) ]]]
|
| 						         ↓
| 					Inside HandlerFunc.ServeHTTP(w, r):
| 					  - f = createProductsHandler (the actual function)
| 					  - Calls: f(w, r)
|
| 						         ↓
| 					createProductsHandler executes:
| 					  - Reads request from r
| 					  - Processes data
| 					  - Writes response through w
|
|						         ↓
| 					Response sent back to client
|
--------------------------------------------------------------------------------------------------
--------------------------------------------------------------------------------------------------

## ServeMux is an HTTP request multiplexer. It matches the URL( http ) of each incoming request( METHOD ) against a
	list(Declared 	inside ServeMux ) of
	registered patterns( ARRAY OF PATTERN => [METHOD][HOST]/[PATH]) ) and calls( to Serve ) the handler( GetProducts, CreateProducts )
	for the pattern that most closely matches the URL( URL Requested METHOD/PATH/PATTERN).

# mux(http.NewServeMux) => http.ServeMux( returns) => requires a Pattern like : [METHOD][HOST]/[PATH]

# handle => takes the needing METHOD  and also the PATH  including the Handler which we need to handle && Push it to
	the mux=>http.ServeMux patterns array

# After getting the METHOD , and Path LIST from Multiple Handle with the handler, also After Getting a Request from URL....
	ServeMux can match the Request against his Patterns Array and can Call the handler for the Pattern Request .

# After ListenAndServe, If a Request Come, Mux=>http.ServeMux will be like :

			:3001, [GET][http://localhost]/[producst]				||`````````````````````````````````````````````````````````````````````````||
			:3001, [POST][http://localhost]/[producst]				|| ===>> All of this are Inside the Patterns array of http.ServeMux  <<=== ||
			:3001, [GET][http://localhost]/[producst/{productsId}]	||~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~||

!!!!!--------------------------------------------------------------------------------------------------------------------------------------------!!!!!
!!!!!--------------------------------------------------------------------------------------------------------------------------------------------!!!!!

-> Handle : is a receiver function of Mux(http.ServeMux), Makes and Returns the Required Pattern That Mux or http.ServeMux Needed :

			func (f *http.ServeMux) Handle("string Pattern(Request METHOD /Path)", Handler http.Handler)

-> http.Handler : is a Interface Type which can Recieve and return ServerHTTP(w,r) type Data , structure like :

					type Handler interface {
    					ServeHTTP(ResponseWriter, *Request)
					}

-> http.HandlerFunc : Converts the passed Argument Function(getProductsHandler, createdDataHandler) or Created Ordinary Handler Function
	to A Handler Type function through a Receiver Function

				type http.HandlerFunc func(ResponseWriter, *Request)
			func (f http.HandlerFunc) ServeHTTP ( ResponseWriter, *Request)

-> http.ServeHTTP : Serve the URL Requested PATTERN/METHOD/PATH to the Router/Mux/http.ServeMux

------------------------------------------------------------------------------------- END ------------------------------------------------------------------
------------------------------------------------------------------------------------- END ------------------------------------------------------------------*/
