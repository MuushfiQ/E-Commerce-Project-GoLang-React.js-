package product

import (
	"ecommerce/database"
	"ecommerce/util"
	"encoding/json"
	"net/http"
)

func (h *Handler) CreateProducts(w http.ResponseWriter, r *http.Request) {
	var newProduct database.Products
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)

	if err != nil {
		http.Error(w, "Please Give me Valid JSON", 400)
		return
	}
	//database.ProductList = append(database.ProductList, newProduct)
	createdProduct := database.Store(newProduct)
	util.SendDataHandler(w, createdProduct, http.StatusCreated)
}
