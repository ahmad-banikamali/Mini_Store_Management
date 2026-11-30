package model

import (
	"errors"
	"strings"
)

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	Stock int    `json:"stock"`
}

func (p *Product) SetPrice(price int) bool {
	if price <= 0 {
		return false
	}
	p.Price = price
	return true
}

func (p *Product) SetName(name string) bool {
	name = strings.TrimSpace(name)
	if len(name) == 0 {
		return false
	}
	p.Name = name
	return true
}

func (p *Product) SetStock(stock int) bool {
	if stock < 0 {
		return false
	}
	p.Stock = stock
	return true
}

func NewProduct(id int, name string, price int, stock int) (Product, error) {
	product := Product{
		Name:  strings.TrimSpace(name),
		Price: price,
		Stock: stock,
		ID:    id,
	}
	err := product.Validate()
	if err != nil {
		return Product{}, err
	}

	return product, nil
}

func (p *Product) Validate() error {
	if p.ID <= 0 {
		return ProductErrorInvalidID
	}
	if len(strings.TrimSpace(p.Name)) == 0 {
		return ProductErrorInvalidName
	}
	if p.Price <= 0 {
		return ProductErrorInvalidPrice
	}
	if p.Stock < 0 {
		return ProductErrorInvalidStock
	}
	return nil
}

var ProductErrorInvalidStock = errors.New("invalid stock")
var ProductErrorInvalidPrice = errors.New("invalid price")
var ProductErrorInvalidName = errors.New("invalid product name")
var ProductErrorInvalidID = errors.New("invalid product id")
var ProductErrorDuplicateID = errors.New("product already exists")
var ProductErrorNotFound = errors.New("product not found")
var ProductErrorInvalidQuantity = errors.New("quantity must be positive")
var ProductErrorLargeQuantity = errors.New("quantity is greater than the stock")
var ProductErrorOverflowQuantity = errors.New("quantity is so great")
var ProductErrorOverflowPrice = errors.New("total price overflow")
var ProductErrorInvalidRemoval = errors.New("product stock is not zero")
var ProductErrorChangeStock = errors.New("change stock failed")
