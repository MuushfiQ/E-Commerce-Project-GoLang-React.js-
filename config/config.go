package config

import (
	"fmt"
	"os"
	"strconv"
	"github.com/joho/godotenv"
)

var Configurations Config

type Config struct {
	Version     string
	ServiceName string
	HttpPort    int
	Jwtsecret	string 
}

func loadConfig() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Env Not Loaded")
	}
	version := os.Getenv("VERSION")
	if version == "" {
		fmt.Println(" Version is Requied")
		os.Exit(1)
	}
	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		fmt.Println("Service Name Required")
		os.Exit(1)
	}
	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		fmt.Println("Http port is required")
		os.Exit(1)
	}
	port, err := strconv.ParseInt(httpPort, 10, 64)
	if err != nil {
		fmt.Println("Port must be number")
		os.Exit(1)
	}
	secretToken := os.Getenv("JWT_SECRET_KEY")
	if secretToken ==""{
		fmt.Println("Secret Key needed")
		os.Exit(1)
	} 
	Configurations = Config{
		Version:     version,
		ServiceName: serviceName,
		HttpPort:    int(port),
		Jwtsecret: secretToken,	 
	}


}
func GetConfig() Config {
	loadConfig()
	//fmt.Println("ConGratulations Print : ", Configurations)
	return Configurations
}
