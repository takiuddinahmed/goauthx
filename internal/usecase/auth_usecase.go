package usecase

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/takiuddinahmed/goauthx/config"
	"github.com/takiuddinahmed/goauthx/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase struct {
	userRepo  domain.AuthRepository
	tokenRepo domain.TokenRepository
	config    *config.Config
}

func NewAuthUsecase(userRepo domain.AuthRepository, tokenRepo domain.TokenRepository, config *config.Config) domain.AuthUsecase {
	return &AuthUsecase{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		config:    config,
	}
}

func (u *AuthUsecase) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.Token, error) {
	// Check if email exists
	_, err := u.userRepo.GetUserByEmail(ctx, req.Email)
	if err == nil {
		return nil, domain.ErrEmailExists
	}

	// Check if username exists
	_, err = u.userRepo.GetUserByUsername(ctx, req.Username)
	if err == nil {
		return nil, domain.ErrUsernameExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &domain.User{
		Email:     req.Email,
		Username:  req.Username,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	if err := u.userRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	// Generate tokens
	return u.generateTokens(user)
}

func (u *AuthUsecase) Login(ctx context.Context, req *domain.LoginRequest) (*domain.Token, error) {
	// Get user by email
	user, err := u.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	// Generate tokens
	return u.generateTokens(user)
}

func (u *AuthUsecase) Logout(ctx context.Context, accessToken string) error {
	return u.tokenRepo.DeleteToken(ctx, accessToken)
}

func (u *AuthUsecase) generateTokens(user *domain.User) (*domain.Token, error) {
	// Generate access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Duration(domain.AccessTokenExpiration) * time.Second).Unix(),
	})

	accessTokenString, err := accessToken.SignedString([]byte(u.config.JWT.SecretKey))
	if err != nil {
		return nil, err
	}

	// Generate refresh token
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Duration(domain.RefreshTokenExpiration) * time.Second).Unix(),
	})

	refreshTokenString, err := refreshToken.SignedString([]byte(u.config.JWT.SecretKey))
	if err != nil {
		return nil, err
	}

	token := &domain.Token{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		TokenType:    domain.TokenTypeBearer,
		ExpiresIn:    domain.AccessTokenExpiration,
		CreatedAt:    time.Now(),
	}

	return token, nil
}
