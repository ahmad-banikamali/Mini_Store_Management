package main

import (
	"Mini_Store_Management/handler"
	"Mini_Store_Management/repository"
	"log"
	"net/http"
)

func main() {
	mux := NewServerMux()
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalln(err.Error())
	}
}

func NewServerMux() *http.ServeMux {
	repo := repository.NewRepository()
	productHandler := handler.NewProductHandler(repo)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", productHandler.GetProducts)
	mux.HandleFunc("POST /products", productHandler.AddProduct)
	mux.HandleFunc("GET /products/{id}", productHandler.GetProductByID)
	return mux
}
