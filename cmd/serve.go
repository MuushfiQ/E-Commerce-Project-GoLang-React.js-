package cmd

import (
	"ecommerce/config"
	"ecommerce/database"
	"ecommerce/rest"
)
func Start(){
		database.ProductsHandler()
		cnf := config.GetConfig()
		rest.Server(cnf)
		
}