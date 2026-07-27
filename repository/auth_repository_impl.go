package repository

import (
	"authDemo/database"
	"authDemo/models"
	"time"
)

type authRepository struct {
}

func NewAuthRepository() AuthRepository {
	return &authRepository{}
}

func (r *authRepository) CreateUser(user *models.User) error {
	// Implement the logic to create a user in the database

	query := "INSERT INTO users (name, email, password, phone, role) VALUES (?, ?, ?, ?, ?)"
	result, err := database.DB.Exec(query, user.Name, user.Email, user.Password, user.Phone, user.Role)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = int(id)

	return nil
}

func (r *authRepository) GetUserByEmail(email string) (*models.User, error) {
	// Implement the logic to retrieve a user by email from the database
	var user models.User
	query := "SELECT id, name, email, password, phone, role FROM users WHERE email = ?"
	err := database.DB.QueryRow(query, email).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Phone, &user.Role)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *authRepository) GetUserByID(id int) (*models.User, error) {
	// Implement the logic to retrieve a user by ID from the database
	var user models.User
	query := "SELECT id, name, email, password, phone, role FROM users WHERE id = ?"
	err := database.DB.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Phone, &user.Role)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *authRepository) UpdateUser(user *models.User) error {
	// Implement the logic to update a user in the database
	query := "UPDATE users SET name = ?, email = ?, password = ?, phone = ?, role = ? WHERE id = ?"
	_, err := database.DB.Exec(query, user.Name, user.Email, user.Password, user.Phone, user.Role, user.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *authRepository) ClearResetToken(userID int) error {

	query := `
		UPDATE users
		SET reset_token = NULL,
		    reset_token_expiry = NULL
		WHERE id = ?
	`

	_, err := database.DB.Exec(query, userID)
	return err
}
func (r *authRepository) GetUserByResetToken(token string) (*models.User, error) {

	var user models.User

	query := `
		SELECT id,
		       name,
		       email,
		       password,
		       phone,
		       role,
		       reset_token,
		       reset_token_expiry
		FROM users
		WHERE reset_token = ?
	`

	err := database.DB.QueryRow(query, token).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.Phone,
		&user.Role,
		&user.ResetToken,
		&user.ResetTokenExpiry,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
func (r *authRepository) UpdateResetToken(userID int, token string, expiry time.Time) error {

	query := `
		UPDATE users
		SET reset_token = ?, reset_token_expiry = ?
		WHERE id = ?
	`

	_, err := database.DB.Exec(query, token, expiry, userID)
	return err
}
func (r *authRepository) ChangePassword(userID int, password string) error {

	query := `
		UPDATE users
		SET password = ?
		WHERE id = ?
	`

	_, err := database.DB.Exec(query, password, userID)
	return err
}
