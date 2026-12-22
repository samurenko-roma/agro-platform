package auth

import "github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"

type LoginRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}
type User struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
type LoginResult struct {
	TokenPair    *jwt.TokenPair `json:"tokenPair"`
	User         User           `json:"user"`
	CurrentOrgId string         `json:"currentOrgId,omitempty"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// RefreshRequest запрос на обновление токена
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// RefreshResponse ответ с новой парой токенов
type RefreshResponse struct {
	TokenPair *jwt.TokenPair `json:"tokenPair"`
}

// RegisterRequest запрос на регистрацию
type RegisterRequest struct {
	Email            string  `json:"email"`
	Username         string  `json:"username"`
	Password         string  `json:"password"`
	FirstName        string  `json:"first_name"`
	LastName         string  `json:"last_name"`
	Phone            string  `json:"phone"`
	OrganizationName *string `json:"company,omitempty"`
}

// RegisterResponse ответ на регистрацию
type RegisterResponse struct {
	TokenPair    *jwt.TokenPair `json:"tokenPair"`
	User         User           `json:"user"`
	CurrentOrgId string         `json:"currentOrgId,omitempty"`
}
