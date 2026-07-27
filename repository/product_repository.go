package repository

import "authDemo/models"

type ProductRepository interface {
	CreateProduct(product *models.Product) error
	GetProductByID(id int) (*models.Product, error)
	UpdateProduct(product *models.Product) error
	DeleteProduct(id int) error
	GetAllProducts() ([]*models.Product, error)
}
