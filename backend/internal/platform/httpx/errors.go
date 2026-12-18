// Package httpx holds the HTTP pieces shared by every feature: error body, common middleware and the
// base Gin engine. Feature routes live in each feature's adapter/in/http package.
package httpx

import (
	"github.com/gin-gonic/gin"
)

// Error codes the frontend maps to i18n messages. Feature-specific codes live in the feature.
const (
	CodeValidation         = "validation_error"
	CodeInvalidCredentials = "invalid_credentials"
	CodeUnauthorized       = "unauthorized"
	CodeForbidden          = "forbidden"
	CodeRateLimited        = "rate_limited"
	CodeNotFound           = "not_found"
	CodeInternal           = "internal_error"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// AbortError stops the request with the standard JSON error body.
func AbortError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorBody{Error: errorDetail{Code: code, Message: message}})
}
