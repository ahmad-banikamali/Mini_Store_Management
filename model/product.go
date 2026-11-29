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
		return errors.New("invalid product id")
	}
	if len(strings.TrimSpace(p.Name)) == 0 {
		return errors.New("name is empty")
	}
	if p.Price <= 0 {
		return errors.New("price is less than or equal to 0")
	}
	if p.Stock < 0 {
		return errors.New("stock is less than 0")
	}
	return nil
}
