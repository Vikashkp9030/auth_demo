package service

import "authDemo/dto/auth"

type AuthService interface {
	RegisterUser(request *auth.RegisterRequest) (*auth.AuthResponse, error)
	LoginUser(request *auth.LoginRequest) (*auth.AuthResponse, error)
	RefreshToken(refreshToken string) (*auth.AuthResponse, error)

	GetUserByID(id int) (*auth.UserResponse, error)

	ForgotPassword(email string) error
	ResetPassword(token string, newPassword string) error
	ChangePassword(userID int, request *auth.ChangePasswordRequest) error
}
