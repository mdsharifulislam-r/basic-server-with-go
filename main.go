package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/mdhsharifulislam-r/test/config"
	"github.com/mdhsharifulislam-r/test/service"
)

func main() {
	config := config.GetEnv()

	fmt.Printf("Server is running on port %v", config.PORT)
	port := ":" + strconv.Itoa(config.PORT)
	http.HandleFunc("/", service.RootHanlder)
	http.HandleFunc("/user/register", service.RegisterUser)
	http.HandleFunc("/user/login", service.LoginUser)
	err := http.ListenAndServe(port, nil)

	if err != nil {
		log.Fatal("Server is crash")
	}
}
