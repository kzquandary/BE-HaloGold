package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/dto"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/middleware"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/response"
	"github.com/halogold/halogold-backend/internal/application/port/inbound"
)

// AuthHandler translates authentication-related HTTP requests into application
// commands and maps use-case results into the public API response contract.
type AuthHandler struct{ auth inbound.AuthUseCase }

// NewAuthHandler creates an authentication handler backed by the supplied use case.
func NewAuthHandler(auth inbound.AuthUseCase) *AuthHandler { return &AuthHandler{auth: auth} }

// Register handles POST /auth/register. It validates the JSON body, invokes
// AuthUseCase.Register, maps the domain result, and returns HTTP 201.
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteBindingError(c, err)
		return
	}

	result, err := h.auth.Register(c.Request.Context(), inbound.RegisterCommand{
		Name: req.Name, Email: req.Email, Password: req.Password,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "registration completed successfully", dto.MapAuth(result))
}

// Login handles POST /auth/login. It validates credentials, invokes
// AuthUseCase.Login, and returns the authenticated user with a token pair.
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteBindingError(c, err)
		return
	}

	result, err := h.auth.Login(c.Request.Context(), inbound.LoginCommand{
		Email: req.Email, Password: req.Password,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "login completed successfully", dto.MapAuth(result))
}

// Refresh handles POST /auth/refresh. It forwards the presented refresh token
// to AuthUseCase.Refresh and returns the rotated token pair.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteBindingError(c, err)
		return
	}

	pair, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "token refreshed successfully", dto.MapToken(pair))
}

// Logout handles POST /auth/logout. It reads the authenticated user from
// middleware context, validates the body, and revokes the supplied refresh token.
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		response.Failure(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication is required", nil)
		return
	}

	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteBindingError(c, err)
		return
	}
	if err := h.auth.Logout(c.Request.Context(), userID, req.RefreshToken); err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "logout completed successfully", nil)
}

// Me handles GET /auth/me. It retrieves the authenticated principal from
// middleware context and returns the current user profile.
func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		response.Failure(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication is required", nil)
		return
	}

	user, err := h.auth.GetProfile(c.Request.Context(), userID)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "profile retrieved successfully", dto.MapUser(user))
}
