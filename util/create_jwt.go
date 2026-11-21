package util

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
)
type Header struct{
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}
type Payload struct{
	Sub  		int 	`json:"sub"`//user Id
	FirstName 	string	`json:"first_name"`
	LastName 	string 	`json:"last_name"`
	Email 		string 	`json:"email"`
	IsShopOwner string 	`json:"is_shop_owner"`
}
func CreateJwt(secret string, data Payload)(string, error){
	header := Header{
		Alg : "HS256",
		Typ : "JWT",
	}
 	byteArrHeader, err :=json.Marshal(header)
	if err != nil {
		return"", err
	}

	HeaderB64 := base64UrlEncode(byteArrHeader)

	byteArrData, err := json.Marshal(data)
	if err != nil{
		return"", err
	}
	
	PayloadB64 := base64UrlEncode(byteArrData)

	messageB64 := HeaderB64 + "." + PayloadB64
	
	
	byteHeader := []byte(secret)
	byteMessage := []byte(messageB64)
	
	h:= hmac.New(sha256.New,byteHeader)
	h.Write(byteMessage)
	signature := h.Sum(nil)
	signatureB64 := base64UrlEncode(signature)

	jwt := HeaderB64 + "." + PayloadB64 + "." + signatureB64

	return jwt, nil
}

func base64UrlEncode(data []byte)string {
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(data)
}