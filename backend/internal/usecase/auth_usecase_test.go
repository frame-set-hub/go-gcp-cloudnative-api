package usecase_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
)

type mockUserRepo struct{ mock.Mock }

func (m *mockUserRepo) Create(ctx context.Context, u *domain.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	u, _ := args.Get(0).(*domain.User)
	return u, args.Error(1)
}

func (m *mockUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	u, _ := args.Get(0).(*domain.User)
	return u, args.Error(1)
}

type mockJWT struct{ mock.Mock }

func (m *mockJWT) GenerateToken(userID uuid.UUID, email string) (string, error) {
	args := m.Called(userID, email)
	return args.String(0), args.Error(1)
}

func (m *mockJWT) ValidateToken(token string) (uuid.UUID, string, error) {
	args := m.Called(token)
	id, _ := args.Get(0).(uuid.UUID)
	return id, args.String(1), args.Error(2)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	repo := new(mockUserRepo)
	j := new(mockJWT)
	uc := usecase.NewAuthUseCase(repo, j)

	repo.On("Create", mock.Anything, mock.Anything).Return(domain.ErrEmailAlreadyExists)

	_, err := uc.Register(context.Background(), usecase.RegisterInput{
		Email: "a@b.com", Password: "password1", Name: "A",
	})
	assert.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
	repo.AssertExpectations(t)
}

func TestLogin_InvalidPassword(t *testing.T) {
	repo := new(mockUserRepo)
	j := new(mockJWT)
	uc := usecase.NewAuthUseCase(repo, j)

	repo.On("FindByEmail", mock.Anything, "a@b.com").Return(&domain.User{
		ID:       uuid.New(),
		Email:    "a@b.com",
		Password: "$2a$10$xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
	}, nil)

	_, err := uc.Login(context.Background(), usecase.LoginInput{Email: "a@b.com", Password: "wrongpass"})
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestLogin_UserNotFound(t *testing.T) {
	repo := new(mockUserRepo)
	j := new(mockJWT)
	uc := usecase.NewAuthUseCase(repo, j)
	repo.On("FindByEmail", mock.Anything, "x@y.com").Return(nil, domain.ErrNotFound)
	_, err := uc.Login(context.Background(), usecase.LoginInput{Email: "x@y.com", Password: "password1"})
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
}

func TestLogin_InvalidEmailFormat(t *testing.T) {
	repo := new(mockUserRepo)
	j := new(mockJWT)
	uc := usecase.NewAuthUseCase(repo, j)
	_, err := uc.Login(context.Background(), usecase.LoginInput{Email: "not-an-email", Password: "password1"})
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
	repo.AssertNotCalled(t, "FindByEmail", mock.Anything, mock.Anything)
}

func TestRegister_InvalidEmailFormat(t *testing.T) {
	uc := usecase.NewAuthUseCase(new(mockUserRepo), new(mockJWT))
	_, err := uc.Register(context.Background(), usecase.RegisterInput{
		Email: "User <bad>", Password: "password123", Name: "N",
	})
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
}
