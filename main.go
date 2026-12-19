package main

import (
	"ecommerce/cmd"
	//"ecommerce/util"
	//"net/http"
	//"ecommerce/config"
	//"ecommerce/database"
	//"ecommerce/server"
	//"fmt"
)
func main(){
	//base43 Url Encoding
	
	// jwt, err := util.CreateJwt("MushfiqAlJamim", util.Payload{
	// 	Sub : 45,
	// 	FirstName : "Mushfiq",
	// 	LastName : "Jamim",
	// 	Email : "mushfiqaj@gmail.com",
	// 	IsShopOwner : false,
	// })
	// if err != nil {
	// 	fmt.Println(err)
	// 	return 
	// }
	// fmt.Println(jwt)
	cmd.Serve()
}

// func main() {
// 	//products.ProductsHandler()
// 	cmd.Start()
// }
// func init(){
// 	database.ProductsHandler()
// } ///----------> I have done this on handlers.getProductsHandler XXXXXXXXXXX
