package repository

import (
	"Mini_Store_Management/model"
	"math"
	"slices"
)

type Repository struct {
	products []model.Product
}

func NewRepository() *Repository {
	return &Repository{
		products: make([]model.Product, 0, 2),
	}
}

func (r *Repository) ListProducts() []model.Product {
	p := make([]model.Product, len(r.products))
	copy(p, r.products)
	return p
}

func (r *Repository) Add(p model.Product) error {
	err := p.Validate()
	if err != nil {
		return err
	}

	i := r.FindProductIndex(p.ID)
	if i != -1 {
		return model.ProductErrorDuplicateID
	}
	r.products = append(r.products, p)
	return nil
}

func (r *Repository) FindProductIndex(id int) int {
	return slices.IndexFunc(r.products, func(product model.Product) bool {
		return product.ID == id
	})
}

func (r *Repository) FindByID(id int) (model.Product, error) {
	index := r.FindProductIndex(id)
	if index == -1 {
		return model.Product{}, model.ProductErrorNotFound
	}
	product := r.products[index]

	return product, nil
}

func (r *Repository) IncreaseStock(id int, quantity int) error {
	i := r.FindProductIndex(id)
	if i == -1 {
		return model.ProductErrorNotFound
	}

	if quantity <= 0 {
		return model.ProductErrorInvalidQuantity
	}

	if quantity > math.MaxInt-r.products[i].Stock {
		return model.ProductErrorOverflowQuantity
	}

	ok := r.products[i].SetStock(r.products[i].Stock + quantity)
	if !ok {
		return model.ProductErrorChangeStock
	}
	return nil
}

func (r *Repository) DecreaseStock(id int, quantity int) error {
	i := r.FindProductIndex(id)
	if i == -1 {
		return model.ProductErrorNotFound
	}

	if quantity <= 0 {
		return model.ProductErrorInvalidQuantity
	}

	if quantity > r.products[i].Stock {
		return model.ProductErrorLargeQuantity
	}

	ok := r.products[i].SetStock(r.products[i].Stock - quantity)
	if !ok {
		return model.ProductErrorChangeStock
	}
	return nil
}

func (r *Repository) Purchase(id int, quantity int) (int, error) {
	i := r.FindProductIndex(id)
	if i == -1 {
		return 0, model.ProductErrorNotFound
	}

	if quantity <= 0 {
		return 0, model.ProductErrorInvalidQuantity
	}

	product := r.products[i]
	if quantity > product.Stock {
		return 0, model.ProductErrorLargeQuantity
	}

	if quantity > math.MaxInt/product.Price {
		return 0, model.ProductErrorOverflowPrice
	}

	ok := r.products[i].SetStock(r.products[i].Stock - quantity)
	if !ok {
		return 0, model.ProductErrorChangeStock
	}
	return quantity * product.Price, nil
}

func (r *Repository) Remove(id int) error {
	i := r.FindProductIndex(id)
	if i == -1 {
		return model.ProductErrorNotFound
	}

	if r.products[i].Stock != 0 {
		return model.ProductErrorInvalidRemoval
	}

	r.products = slices.Delete(r.products, i, i+1)
	return nil
}
