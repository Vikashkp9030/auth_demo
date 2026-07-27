package service

import "authDemo/dto"

type ProductService interface {
	CreateProduct(request *dto.CreateProductRequest) (*dto.ProductResponse, error)
	GetProductByID(id int) (*dto.ProductResponse, error)
	UpdateProduct(id int, request *dto.UpdateProductRequest) (*dto.ProductResponse, error)
	DeleteProduct(id int) error
	GetAllProducts() ([]*dto.ProductResponse, error)
}
