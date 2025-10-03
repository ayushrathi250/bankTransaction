package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ayushrathi250/bankTransaction/pkg/routes"
	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()
	routes.RegisterBankRoutes(r)
	http.Handle("/", r)
	fmt.Println(" Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
