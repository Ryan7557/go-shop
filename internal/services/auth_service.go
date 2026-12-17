package services

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Ryan7557/go-shop/internal/config"
	"github.com/Ryan7557/go-shop/internal/dto"
	"github.com/Ryan7557/go-shop/internal/events"
	"github.com/Ryan7557/go-shop/internal/models"
	"github.com/Ryan7557/go-shop/internal/notifications"
	"github.com/Ryan7557/go-shop/internal/repositories"
	"github.com/Ryan7557/go-shop/internal/utils"
)

var _ AuthServiceInterface = (*AuthService)(nil)

type AuthService struct {
	userRepo       repositories.UserRepositoryInterface
	cartRepo       repositories.CartRepositoryInterface
	config         *config.Config
	eventPublisher events.Publisher
}

func NewAuthService(config *config.Config,
	eventPublisher events.Publisher,
	userRepo repositories.UserRepositoryInterface,
	cartRepo repositories.CartRepositoryInterface,
) *AuthService {
	return &AuthService{
		config:         config,
		eventPublisher: eventPublisher,
		userRepo:       userRepo,
		cartRepo:       cartRepo,
	}
}

func (s *AuthService) Register(req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Check if user exists in the database
	if _, err := s.userRepo.GetByEmail(req.Email); err == nil {
		return nil, errors.New("you cannot register with this email")
	}

	// Hash password
	hashedPassword, err := utils.HashedPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create user
	user := models.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Role:      models.UserRoleCustomer,
	}
	if err := s.userRepo.Create(&user); err != nil {
		return nil, err
	}

	if err := s.eventPublisher.Publish(
		notifications.UserRegistered,
		&user, map[string]string{},
	); err != nil {
		return nil, fmt.Errorf("unable to publish user registration event: %w", err)
	}

	// create a cart
	cart := models.Cart{UserID: user.ID}
	if err := s.cartRepo.Create(&cart); err != nil {
		fmt.Println("Unable to create cart")
		_ = err
	}

	// generate token
	return s.generateAuthResponse(&user)
}

func (s *AuthService) Login(req *dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.userRepo.GetByEmailAndActive(req.Email, true)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	response, err := s.generateAuthResponse(user)
	if err != nil {
		return nil, err
	}

	if err := s.eventPublisher.Publish(notifications.UserloggedIn, &user, map[string]string{}); err != nil {
		return nil, fmt.Errorf("unable to publish user login event: %w", err)
	}

	return response, nil
}

func (s *AuthService) RefreshToken(req *dto.RefreshTokenRequest) (*dto.AuthResponse, error) {
	claims, err := utils.ValidateToken(req.RefreshToken, s.config.JWT.Secret)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	refreshToken, err := s.userRepo.GetValidRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("refresh token not found or expired")
	}

	user, err := s.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if err := s.userRepo.DeleteRefreshTokenByID(refreshToken.ID); err != nil {
		log.Println(err)
		_ = err
	}

	return s.generateAuthResponse(user)
}

func (s *AuthService) Logout(refreshToken string) error {
	return s.userRepo.DeleteRefreshToken(refreshToken)
}

func (s *AuthService) generateAuthResponse(user *models.User) (*dto.AuthResponse, error) {
	accessToken, refreshToken, err := utils.GenerateTokenPair(
		&s.config.JWT,
		user.ID,
		user.Email,
		string(user.Role),
	)
	if err != nil {
		return nil, err
	}

	refreshTokenModel := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(s.config.JWT.RefreshTokenExpires),
	}

	if err := s.userRepo.CreateRefreshToken(&refreshTokenModel); err != nil {
		log.Println(err)
		_ = err
	}

	return &dto.AuthResponse{
		User: dto.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Phone:     user.Phone,
			Role:      string(user.Role),
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
