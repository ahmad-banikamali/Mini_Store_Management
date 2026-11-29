package main

import (
	"Mini_Store_Management/handler"
	"Mini_Store_Management/model"
	"Mini_Store_Management/repository"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerRouting(t *testing.T) {
	mux := NewServerMux()
	request := httptest.NewRequest(http.MethodGet, "/products", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", response.Code, http.StatusOK)
	}
	if response.Header().Get("Content-Type") != "application/json" {
		t.Errorf("handler returned wrong content type: got %v want %v", response.Header().Get("Content-Type"), "application/json")
	}
}

func TestProductHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/products", nil)
	response := httptest.NewRecorder()
	repo := repository.NewRepository()
	product, e := model.NewProduct(1, "a", 1, 1)
	if e != nil {
		t.Fatal(e)
	}
	e = repo.Add(product)
	if e != nil {
		t.Fatal(e)
	}
	productHandler := handler.NewProductHandler(repo)
	productHandler.GetProducts(response, request)
	if response.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", response.Code, http.StatusOK)
	}
	if response.Header().Get("Content-Type") != "application/json" {
		t.Errorf("handler returned wrong content type: got %v want %v", response.Header().Get("Content-Type"), "application/json")
	}
	var res []model.Product
	err := json.Unmarshal(response.Body.Bytes(), &res)
	if err != nil {
		t.Errorf("handler returned unexpected err: got %v want %v", err, nil)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 product, got %d", len(res))
	}

	if res[0].ID != product.ID || res[0].Name != product.Name || res[0].Stock != product.Stock || res[0].Price != product.Price {
		t.Errorf("handler returned wrong body: got %v want %v", res, product)
	}

}
