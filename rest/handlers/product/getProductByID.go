package product

import (
	"ecommerce/database"
	"ecommerce/util"
	"net/http"
	"strconv"
)

func (h *Handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("productId") // extract path parameter (expects route like /products/{productId})
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	product := database.Get(id)
	if product == nil{
		util.SendError(w, 404,"Product not found")
		return
	}else{
		util.SendDataHandler(w, product, 200)
	} 
	
	
}
