package repository

import (
	"authDemo/models"
	"time"
)

type AuthRepository interface {
	CreateUser(user *models.User) error
	GetUserByEmail(email string) (*models.User, error)
	GetUserByID(id int) (*models.User, error)
	UpdateUser(user *models.User) error

	UpdateResetToken(userID int, token string, expiry time.Time) error
	GetUserByResetToken(token string) (*models.User, error)
	ChangePassword(userID int, password string) error
	ClearResetToken(userID int) error
}
