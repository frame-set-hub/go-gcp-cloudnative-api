package usecase

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"
)

func parseAuthEmail(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", domain.ErrInvalidInput
	}
	addr, err := mail.ParseAddress(s)
	if err != nil {
		return "", domain.ErrInvalidInput
	}
	if strings.TrimSpace(addr.Name) != "" {
		return "", domain.ErrInvalidInput
	}
	email := strings.ToLower(strings.TrimSpace(addr.Address))
	if email == "" {
		return "", domain.ErrInvalidInput
	}
	return email, nil
}

type AuthUseCase struct {
	users UserRepository
	jwt   JWTService
}

func NewAuthUseCase(users UserRepository, jwt JWTService) *AuthUseCase {
	return &AuthUseCase{users: users, jwt: jwt}
}

func (a *AuthUseCase) Register(ctx context.Context, in RegisterInput) (*AuthOutput, error) {
	email, err := parseAuthEmail(in.Email)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if in.Password == "" || name == "" {
		return nil, domain.ErrInvalidInput
	}
	if len(in.Password) < 8 {
		return nil, domain.ErrInvalidInput
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &domain.User{
		Email:    email,
		Password: string(hash),
		Name:     name,
	}
	if err := a.users.Create(ctx, u); err != nil {
		if errors.Is(err, domain.ErrEmailAlreadyExists) {
			return nil, domain.ErrEmailAlreadyExists
		}
		return nil, err
	}

	token, err := a.jwt.GenerateToken(u.ID, u.Email)
	if err != nil {
		return nil, err
	}

	out := userAuthOut(u, token)
	return &out, nil
}

func (a *AuthUseCase) Login(ctx context.Context, in LoginInput) (*AuthOutput, error) {
	email, err := parseAuthEmail(in.Email)
	if err != nil {
		return nil, err
	}
	if in.Password == "" {
		return nil, domain.ErrInvalidInput
	}

	u, err := a.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	token, err := a.jwt.GenerateToken(u.ID, u.Email)
	if err != nil {
		return nil, err
	}

	out := userAuthOut(u, token)
	return &out, nil
}

func userAuthOut(u *domain.User, token string) AuthOutput {
	safe := *u
	safe.Password = ""
	return AuthOutput{
		Token: token,
		User:  UserToDTO(&safe),
	}
}
