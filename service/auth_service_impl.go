package service

import (
	authdto "authDemo/dto/auth"
	"authDemo/models"
	"authDemo/repository"
	"authDemo/utils"
	"errors"
)

type authService struct {
	authRepository repository.AuthRepository
}

func NewAuthService(authRepository repository.AuthRepository) AuthService {
	return &authService{
		authRepository: authRepository,
	}
}

// Register User
func (s *authService) RegisterUser(request *authdto.RegisterRequest) (*authdto.AuthResponse, error) {

	// Check if email already exists
	existingUser, err := s.authRepository.GetUserByEmail(request.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(request.Password)
	if err != nil {
		return nil, err
	}

	// Create user model
	user := &models.User{
		Name:     request.Name,
		Email:    request.Email,
		Phone:    request.Phone,
		Password: hashedPassword,
		Role:     "USER",
	}

	// Save user
	err = s.authRepository.CreateUser(user)
	if err != nil {
		return nil, err
	}

	// Generate Access Token
	accessToken, err := utils.GenerateAccessToken(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		return nil, err
	}

	// Generate Refresh Token
	refreshToken, err := utils.GenerateRefreshToken(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		return nil, err
	}

	return &authdto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: authdto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Phone: user.Phone,
			Role:  user.Role,
		},
	}, nil
}

// Login User
func (s *authService) LoginUser(request *authdto.LoginRequest) (*authdto.AuthResponse, error) {

	// Find user by email
	user, err := s.authRepository.GetUserByEmail(request.Email)
	if err != nil {
		return nil, errors.New("Not present email or password" + err.Error())
	}

	// Compare password
	err = utils.CheckPassword(user.Password, request.Password)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate Access Token
	accessToken, err := utils.GenerateAccessToken(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		return nil, err
	}

	// Generate Refresh Token
	refreshToken, err := utils.GenerateRefreshToken(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		return nil, err
	}

	return &authdto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: authdto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Phone: user.Phone,
			Role:  user.Role,
		},
	}, nil
}

// Refresh Token
func (s *authService) RefreshToken(refreshToken string) (*authdto.AuthResponse, error) {

	// Validate refresh token
	claims, err := utils.ValidateToken(refreshToken)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	// Get user from database
	user, err := s.authRepository.GetUserByID(claims.UserID)
	if err != nil {
		return nil, errors.New("user not found" + err.Error())
	}

	// Generate new access token
	accessToken, err := utils.GenerateAccessToken(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		return nil, err
	}

	// Generate new refresh token
	newRefreshToken, err := utils.GenerateRefreshToken(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		return nil, err
	}

	return &authdto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		User: authdto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Phone: user.Phone,
			Role:  user.Role,
		},
	}, nil
}

// Get User By ID
func (s *authService) GetUserByID(id int) (*authdto.UserResponse, error) {

	user, err := s.authRepository.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	return &authdto.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Phone: user.Phone,
		Role:  user.Role,
	}, nil
}
func (s *authService) ChangePassword(userID int, request *authdto.ChangePasswordRequest) error {

	// Get user
	user, err := s.authRepository.GetUserByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	// Verify old password
	err = utils.CheckPassword(user.Password, request.OldPassword)
	if err != nil {
		return errors.New("old password is incorrect")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(request.NewPassword)
	if err != nil {
		return err
	}

	// Update password
	err = s.authRepository.ChangePassword(userID, hashedPassword)
	if err != nil {
		return err
	}

	return nil
}

// Forgot Password
func (s *authService) ForgotPassword(email string) error {
	return errors.New("forgot password not implemented")
}

// Reset Password
func (s *authService) ResetPassword(token string, newPassword string) error {
	return errors.New("reset password not implemented")
}
