package handler

import (
	"Mini_Store_Management/repository"
	"encoding/json"
	"net/http"
)

type ProductHandler struct {
	repo repository.Repository
}

func NewProductHandler(repo repository.Repository) ProductHandler {
	return ProductHandler{repo}
}

func (handler ProductHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	products := handler.repo.ListProducts()
	productsJson, err := json.Marshal(products)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(productsJson)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}
