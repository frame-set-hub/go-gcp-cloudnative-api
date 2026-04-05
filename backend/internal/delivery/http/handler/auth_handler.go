package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
	"github.com/framest/go-gcp-cloudnative-api/backend/pkg/response"
)

type AuthHandler struct {
	uc *usecase.AuthUseCase
}

func NewAuthHandler(uc *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

type registerBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var body registerBody
	if err := c.ShouldBindJSON(&body); err != nil {
		response.JSONError(c, 400, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	if strings.TrimSpace(body.Email) == "" || body.Password == "" || strings.TrimSpace(body.Name) == "" {
		response.JSONError(c, 400, "VALIDATION_ERROR", "email, password, and name are required")
		return
	}
	out, err := h.uc.Register(c.Request.Context(), usecase.RegisterInput{
		Email:    body.Email,
		Password: body.Password,
		Name:     body.Name,
	})
	if err != nil {
		writeAuthErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, out)
}

type loginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var body loginBody
	if err := c.ShouldBindJSON(&body); err != nil {
		response.JSONError(c, 400, "VALIDATION_ERROR", "invalid JSON body")
		return
	}
	out, err := h.uc.Login(c.Request.Context(), usecase.LoginInput{
		Email:    body.Email,
		Password: body.Password,
	})
	if err != nil {
		writeAuthErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func writeAuthErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrInvalidInput):
		response.JSONError(c, 400, "VALIDATION_ERROR", err.Error())
	case errors.Is(err, usecase.ErrEmailAlreadyExists):
		response.JSONError(c, 409, "CONFLICT", "email already registered")
	case errors.Is(err, usecase.ErrInvalidCredentials):
		response.JSONError(c, 401, "UNAUTHORIZED", "invalid email or password")
	default:
		response.JSONError(c, 500, "INTERNAL_ERROR", "internal server error")
	}
}
