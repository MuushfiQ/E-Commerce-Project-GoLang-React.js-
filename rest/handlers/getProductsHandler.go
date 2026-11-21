package handlers

import (
	"ecommerce/database"
	"fmt"
	"ecommerce/util"
	"net/http"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	fmt.Println("AMI GET PRODUCT")
	util.SendDataHandler(w, database.List(), 200)
}
