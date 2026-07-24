package dto

// RegisterRequest defines the validated HTTP request body for the corresponding endpoint.
type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100" example:"Nur Faid"`
	Email    string `json:"email" binding:"required,email,max=255" example:"nur.faid@kzquandary.com"`
	Password string `json:"password" binding:"required,min=8,max=72" example:"StrongPass123!"`
}

// LoginRequest defines the validated HTTP request body for the corresponding endpoint.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255" example:"nur.faid@kzquandary.com"`
	Password string `json:"password" binding:"required,min=8,max=72" example:"StrongPass123!"`
}

// RefreshRequest defines the validated HTTP request body for the corresponding endpoint.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// LogoutRequest defines the validated HTTP request body for the corresponding endpoint.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// UserData defines the stable HTTP response representation used by JSON and Swagger documentation.
type UserData struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// AuthData defines the stable HTTP response representation used by JSON and Swagger documentation.
type AuthData struct {
	User             UserData `json:"user"`
	AccessToken      string   `json:"access_token"`
	RefreshToken     string   `json:"refresh_token"`
	TokenType        string   `json:"token_type"`
	AccessExpiresAt  string   `json:"access_expires_at"`
	RefreshExpiresAt string   `json:"refresh_expires_at"`
}

// TokenData defines the stable HTTP response representation used by JSON and Swagger documentation.
type TokenData struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	TokenType        string `json:"token_type"`
	AccessExpiresAt  string `json:"access_expires_at"`
	RefreshExpiresAt string `json:"refresh_expires_at"`
}
