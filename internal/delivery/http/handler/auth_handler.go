package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/takiuddinahmed/goauthx/internal/domain"
	"github.com/takiuddinahmed/goauthx/internal/usecase"
)

type AuthHandler struct {
	*BaseHandler
	authUsecase *usecase.AuthUsecase
}

func NewAuthHandler(authUsecase *usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{
		BaseHandler: NewBaseHandler(),
		authUsecase: authUsecase,
	}
}

func (h *AuthHandler) RegisterRoutes(router *gin.RouterGroup) {
	auth := router.Group("/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
		auth.POST("/logout", h.Logout)
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.ValidationError(c, err.Error())
		return
	}

	token, err := h.authUsecase.Register(c.Request.Context(), &req)
	if err != nil {
		switch err {
		case domain.ErrEmailExists:
			h.Error(c, http.StatusConflict, "Email already exists")
		case domain.ErrUsernameExists:
			h.Error(c, http.StatusConflict, "Username already exists")
		default:
			h.Error(c, http.StatusInternalServerError, "Failed to register user")
		}
		return
	}

	h.Success(c, token)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.ValidationError(c, err.Error())
		return
	}

	token, err := h.authUsecase.Login(c.Request.Context(), &req)
	if err != nil {
		switch err {
		case domain.ErrInvalidCredentials:
			h.Error(c, http.StatusUnauthorized, "Invalid email or password")
		default:
			h.Error(c, http.StatusInternalServerError, "Failed to login")
		}
		return
	}

	h.Success(c, token)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	accessToken := c.GetHeader("Authorization")
	if accessToken == "" {
		h.Error(c, http.StatusUnauthorized, "Authorization header is required")
		return
	}

	// Remove "Bearer " prefix if present
	if len(accessToken) > 7 && accessToken[:7] == "Bearer " {
		accessToken = accessToken[7:]
	}

	if err := h.authUsecase.Logout(c.Request.Context(), accessToken); err != nil {
		h.Error(c, http.StatusInternalServerError, "Failed to logout")
		return
	}

	h.Success(c, gin.H{"message": "Successfully logged out"})
}
