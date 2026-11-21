package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"ecommerce/config"
	"ecommerce/database"
	"ecommerce/util"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func CreateProducts(w http.ResponseWriter, r *http.Request) {

	header := r.Header.Get("Authorization")
	if header == "" {
		http.Error(w, "UnAuthorized", http.StatusUnauthorized)
		return
	}
	headerArr := strings.Split(header, " ")
	fmt.Println("----Header Array -----", headerArr)

	if len(headerArr) != 2 {
		http.Error(w, "Invalid Token", http.StatusBadRequest)
		return
	}

	tokenParts := strings.Split(headerArr[1], ".")

	if len(tokenParts) != 3 {
		http.Error(w, "Invalid Token", http.StatusBadRequest)
		return
	}


	jwtHeader := tokenParts[0]
	jwtPayload := tokenParts[1]
	jwtSignature := tokenParts[2]

	message := jwtHeader + "." + jwtPayload
	
	byteMessage := []byte(message)

	cnf := config.GetConfig()
	accessToken := cnf.Jwtsecret

	byteSecret := []byte(accessToken)

	h := hmac.New(sha256.New, byteSecret)
	h.Write(byteMessage)

	hash := h.Sum(nil)
	
	NewSignature := base64UrlEncode(hash)
	
	fmt.Println("New Generated Signature :", NewSignature,"\ncame Signature :", jwtSignature)
	// payload, err := base64.RawURLEncoding.DecodeString(jwtPayload)

	// var data util.Payload
	// err = json.Unmarshal(payload, &data)
	// if err != nil {
	// 	fmt.Println("JSON error:", err)
	// 	return
	// }	

	// newToken, errors := util.CreateJwt(accessToken, data)

	// if errors != nil {
	// 	http.Error(w, "mother Fucker", http.StatusBadRequest)
	// 	return
	// }

	// newTokenSplit := strings.Split(newToken, ".")
	// fmt.Println("--------SIZE OF newTokenSplit---------", len(newTokenSplit))

	if NewSignature != jwtSignature {
		http.Error(w, "MC HAcker ", http.StatusUnauthorized)
		return
	}

	var newProduct database.Products
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)

	if err != nil {
		http.Error(w, "Please Give me Valid JSON", 400)
		return
	}
	//database.ProductList = append(database.ProductList, newProduct)
	createdProduct := database.Store(newProduct)
	util.SendDataHandler(w, createdProduct, 201)
}
func base64UrlEncode(data[] byte )string {
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(data)
}
 