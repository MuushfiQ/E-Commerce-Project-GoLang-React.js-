package product

import (
	"ecommerce/database"
	"ecommerce/util"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	productIDStr := r.PathValue("productId")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		http.Error(w,"Invalid product ID", http.StatusBadRequest)
		return
	}

	var updateList database.Products
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&updateList)
	if err != nil {
		http.Error(w, "Give me Valid JSON", http.StatusBadRequest)
		return
	}

	updateList.ID = productID

	updatedProduct := database.Update(updateList)
	if updatedProduct == nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}
	util.SendDataHandler(w, updatedProduct, http.StatusAccepted)
}