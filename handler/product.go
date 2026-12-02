package handler

import (
	"Mini_Store_Management/model"
	"Mini_Store_Management/repository"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type ProductHandler struct {
	repo *repository.Repository
}

func NewProductHandler(repo *repository.Repository) ProductHandler {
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

func (handler ProductHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := r.PathValue("id")
	idNum, err := strconv.Atoi(id)
	if err != nil || idNum < 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	p, err := handler.repo.FindByID(idNum)
	if err != nil {
		mapProductErrorToHttpCode(err, w)
		return
	}

	err = json.NewEncoder(w).Encode(p)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

func (handler ProductHandler) AddProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	decoder := json.NewDecoder(r.Body)
	var x model.Product
	err := decoder.Decode(&x)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	err = handler.repo.Add(x)
	if err != nil {
		mapProductErrorToHttpCode(err, w)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func mapProductErrorToHttpCode(err error, w http.ResponseWriter) {
	switch {
	case errors.Is(err, model.ProductErrorDuplicateID):
		w.WriteHeader(http.StatusConflict)
	case errors.Is(err, model.ProductErrorInvalidID):
		w.WriteHeader(http.StatusBadRequest)
	case errors.Is(err, model.ProductErrorNotFound):
		w.WriteHeader(http.StatusNotFound)
	case errors.Is(err, model.ProductErrorInvalidPrice):
		w.WriteHeader(http.StatusBadRequest)
	case errors.Is(err, model.ProductErrorInvalidStock):
		w.WriteHeader(http.StatusBadRequest)
	case errors.Is(err, model.ProductErrorInvalidName):
		w.WriteHeader(http.StatusBadRequest)
	case errors.Is(err, model.ProductErrorInvalidQuantity):
		w.WriteHeader(http.StatusBadRequest)
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}
}
