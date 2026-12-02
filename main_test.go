package main

import (
	"Mini_Store_Management/handler"
	"Mini_Store_Management/model"
	"Mini_Store_Management/repository"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

var sample, _ = model.NewProduct(1, "a", 1, 1)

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
	e := repo.Add(sample)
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

	if res[0].ID != sample.ID || res[0].Name != sample.Name || res[0].Stock != sample.Stock || res[0].Price != sample.Price {
		t.Errorf("handler returned wrong body: got %v want %v", res, sample)
	}

}

func TestAddProduct(t *testing.T) {
	mux := NewServerMux()
	product := addProduct(t, mux)

	request := httptest.NewRequest(http.MethodGet, "/products", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", response.Code, http.StatusOK)
	}
	var res []model.Product
	e := json.NewDecoder(response.Body).Decode(&res)
	if e != nil {
		t.Fatal(e)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 product, got %d", len(res))
	}
	if res[0] != product {
		t.Errorf("handler returned wrong body: got %v want %v", res, product)
	}
}

func addProduct(t *testing.T, mux *http.ServeMux) model.Product {
	marshal, err := json.Marshal(sample)
	if err != nil {
		t.Fatal(err)
	}
	n := bytes.NewReader(marshal)
	request := httptest.NewRequest(http.MethodPost, "/products", n)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	want := http.StatusCreated
	if response.Code != want {
		t.Errorf("handler returned wrong status code: got %v want %v", response.Code, want)
	}
	return sample
}

func TestAddProductInvalid(t *testing.T) {
	cases := []struct {
		Name       string
		product    model.Product
		addProduct bool
		httpCode   int
	}{
		{
			Name: "empty name",
			product: model.Product{
				ID:    1,
				Price: 1,
				Stock: 2,
			},
			httpCode: http.StatusBadRequest,
		},
		{
			Name: "duplicate id",
			product: model.Product{
				ID:    sample.ID,
				Name:  "different",
				Price: 10,
				Stock: 5,
			},
			addProduct: true,
			httpCode:   http.StatusConflict,
		},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			mux := NewServerMux()
			cp := make([]model.Product, 0)
			if c.addProduct {
				p := addProduct(t, mux)
				cp = append(cp, p)
			}
			marshal, err := json.Marshal(c.product)
			if err != nil {
				t.Fatal(err)
			}
			n := bytes.NewReader(marshal)
			request := httptest.NewRequest(http.MethodPost, "/products", n)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != c.httpCode {
				t.Errorf("handler returned wrong status code: got %v want %v", response.Code, c.httpCode)
			}
			checkProductNotChanged(t, mux, cp)
		})
	}

}

func checkProductNotChanged(t *testing.T, mux *http.ServeMux, current []model.Product) {
	request := httptest.NewRequest(http.MethodGet, "/products", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", response.Code, http.StatusOK)
	}
	var res []model.Product
	err := json.NewDecoder(response.Body).Decode(&res)
	if err != nil {
		t.Errorf("handler returned unexpected err: got %v want %v", err, nil)
	}
	if len(res) != len(current) {
		t.Errorf("handler returned wrong length: got %v want %v", len(res), len(current))
	} else {
		for i := 0; i < len(res); i++ {
			if res[i] != current[i] {
				t.Errorf("handler returned wrong body: got %v want %v", res, current)
			}
		}
	}

}

func TestGetProductByID(t *testing.T) {
	cases := []struct {
		Name       string
		id         string
		addProduct bool
		httpCode   int
	}{
		{
			Name:       "existing product",
			addProduct: true,
			id:         "1",
			httpCode:   http.StatusOK,
		},
		{
			Name:       "non-existing product",
			addProduct: true,
			id:         "2",
			httpCode:   http.StatusNotFound,
		},
		{
			Name:     "invalid id negative",
			id:       "-1",
			httpCode: http.StatusBadRequest,
		},
		{
			Name:     "invalid id characters",
			id:       "abc",
			httpCode: http.StatusBadRequest,
		},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			mux := NewServerMux()
			var addedProduct model.Product
			if c.addProduct {
				addedProduct = addProduct(t, mux)
			}
			request := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/products/%s", c.id), nil)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != c.httpCode {
				t.Errorf("handler returned wrong status code: got %v want %v", response.Code, c.httpCode)
			}
			if http.StatusOK == response.Code {
				var res model.Product
				e := json.NewDecoder(response.Body).Decode(&res)
				if e != nil {
					t.Fatal(e)
				}
				if res != addedProduct {
					t.Errorf("handler returned wrong body: got %v want %v", res, addedProduct)
				}
			}

		})
	}

}
