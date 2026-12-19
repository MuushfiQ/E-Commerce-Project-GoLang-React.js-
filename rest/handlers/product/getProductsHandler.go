package product

import (
	"ecommerce/database"
	"fmt"
	"ecommerce/util"
	"net/http"
)

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	fmt.Println("AMI GET PRODUCT")
	util.SendDataHandler(w, database.List(), 200)
}
