package usecase

import "github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"

var (
	ErrNotFound           = domain.ErrNotFound
	ErrForbidden          = domain.ErrForbidden
	ErrInvalidInput       = domain.ErrInvalidInput
	ErrEmailAlreadyExists = domain.ErrEmailAlreadyExists
	ErrInvalidCredentials = domain.ErrInvalidCredentials
)
