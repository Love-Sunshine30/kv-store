package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()

	router.HandleFunc("/v1/{key}", PutValue).Methods("PUT")
	router.HandleFunc("/v1/{key}", GetValue).Methods("GET")

	log.Println("Server running on port 8080 ...")
	log.Fatal(http.ListenAndServe(":8080", router))
}
