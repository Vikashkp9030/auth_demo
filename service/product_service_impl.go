package service

import (
	"authDemo/dto"
	"authDemo/models"
	"authDemo/repository"
)

type productServiceImpl struct {
	productRepository repository.ProductRepository
}

func NewProductService(productRepository repository.ProductRepository) ProductService {
	return &productServiceImpl{
		productRepository: productRepository,
	}
}

func (s *productServiceImpl) CreateProduct(request *dto.CreateProductRequest) (*dto.ProductResponse, error) {

	product := &models.Product{
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
		Quantity:    request.Quantity,
		Category:    request.Category,
	}

	err := s.productRepository.CreateProduct(product)
	if err != nil {
		return nil, err
	}

	response := &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Quantity:    product.Quantity,
		Category:    product.Category,
		CreatedAt:   product.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   product.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	return response, nil
}

func (s *productServiceImpl) GetProductByID(id int) (*dto.ProductResponse, error) {

	product, err := s.productRepository.GetProductByID(id)
	if err != nil {
		return nil, err
	}

	response := &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Quantity:    product.Quantity,
		Category:    product.Category,
		CreatedAt:   product.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   product.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	return response, nil
}

func (s *productServiceImpl) UpdateProduct(id int, request *dto.UpdateProductRequest) (*dto.ProductResponse, error) {

	product := &models.Product{
		ID:          id,
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
		Quantity:    request.Quantity,
		Category:    request.Category,
	}

	err := s.productRepository.UpdateProduct(product)
	if err != nil {
		return nil, err
	}

	updatedProduct, err := s.productRepository.GetProductByID(id)
	if err != nil {
		return nil, err
	}

	response := &dto.ProductResponse{
		ID:          updatedProduct.ID,
		Name:        updatedProduct.Name,
		Description: updatedProduct.Description,
		Price:       updatedProduct.Price,
		Quantity:    updatedProduct.Quantity,
		Category:    updatedProduct.Category,
		CreatedAt:   updatedProduct.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   updatedProduct.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	return response, nil
}

func (s *productServiceImpl) DeleteProduct(id int) error {
	return s.productRepository.DeleteProduct(id)
}

func (s *productServiceImpl) GetAllProducts() ([]*dto.ProductResponse, error) {

	products, err := s.productRepository.GetAllProducts()
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.ProductResponse, 0)

	for _, product := range products {
		responses = append(responses, &dto.ProductResponse{
			ID:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Quantity:    product.Quantity,
			Category:    product.Category,
			CreatedAt:   product.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   product.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return responses, nil
}
