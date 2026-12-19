package product

import (
	"ecommerce/database"
	"ecommerce/util"
	"net/http"
	"strconv"
)
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request){
	id := r.PathValue("productId")
	newId, err := strconv.Atoi(id)
	
	if err != nil {
		http.Error(w, " GIVE ME VALID ID", http.StatusBadRequest)
		return 
	}
	product := database.Get(newId)

	if product == nil{
		http.Error(w, "product Not Found , How Can I Delete ?", http.StatusBadRequest)
		return
	}
	database.Delete(newId)
	util.SendDataHandler(w,"Successfully Deleted Data", 201)

}