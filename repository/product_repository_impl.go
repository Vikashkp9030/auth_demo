package repository

import (
	"authDemo/database"
	"authDemo/models"
)

type productRepositoryImpl struct{}

func NewProductRepository() ProductRepository {
	return &productRepositoryImpl{}
}

func (r *productRepositoryImpl) CreateProduct(product *models.Product) error {
	query := "INSERT INTO products (name, description, price, quantity, category) VALUES (?, ?, ?, ?, ?)"
	_, err := database.DB.Exec(query, product.Name, product.Description, product.Price, product.Quantity, product.Category)
	return err
}

func (r *productRepositoryImpl) GetProductByID(id int) (*models.Product, error) {
	query := "SELECT id, name, description, price, quantity, category, created_at, updated_at FROM products WHERE id = ?"
	row := database.DB.QueryRow(query, id)

	product := &models.Product{}
	err := row.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Quantity, &product.Category, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *productRepositoryImpl) UpdateProduct(product *models.Product) error {
	query := "UPDATE products SET name = ?, description = ?, price = ?, quantity = ?, category = ? WHERE id = ?"
	_, err := database.DB.Exec(query, product.Name, product.Description, product.Price, product.Quantity, product.Category, product.ID)
	return err
}

func (r *productRepositoryImpl) DeleteProduct(id int) error {
	query := "DELETE FROM products WHERE id = ?"
	_, err := database.DB.Exec(query, id)
	return err
}

func (r *productRepositoryImpl) GetAllProducts() ([]*models.Product, error) {
	query := "SELECT id, name, description, price, quantity, category, created_at, updated_at FROM products"
	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		product := &models.Product{}
		err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Quantity, &product.Category, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, nil
}
