package http

import (
	"time"

	user "stock-analysis/backend/internal/auth/domain"
)

type loginRequest struct {
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=1,max=128"`
}

type registerRequest struct {
	Email    string `json:"email" binding:"required,max=254"`
	Password string `json:"password" binding:"required,max=128"`
	FullName string `json:"fullName" binding:"required,max=400"` // the real rule (80 characters) is in the domain
}

type profileRequest struct {
	FullName string `json:"fullName" binding:"required,max=400"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required,max=128"`
	NewPassword     string `json:"newPassword" binding:"required,max=128"`
}

type forgotRequest struct {
	Email  string `json:"email" binding:"required,max=254"`
	Locale string `json:"locale" binding:"required"`
}

type resetRequest struct {
	Token    string `json:"token" binding:"required,max=128"`
	Password string `json:"password" binding:"required,max=128"`
}

type userResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	FullName    string `json:"fullName"`
	Role        string `json:"role"`
	HasPassword bool   `json:"hasPassword"`
}

type authResponse struct {
	AccessToken string       `json:"accessToken"`
	TokenType   string       `json:"tokenType"`
	ExpiresAt   time.Time    `json:"expiresAt"`
	User        userResponse `json:"user"`
}

func toUserResponse(u user.User) userResponse {
	return userResponse{ID: u.ID, Email: u.Email, FullName: u.FullName, Role: string(u.Role), HasPassword: u.HasPassword()}
}
