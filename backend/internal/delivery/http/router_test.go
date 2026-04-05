package httpdelivery

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	authinfra "github.com/framest/go-gcp-cloudnative-api/backend/internal/infrastructure/auth"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
)

type mockUserRepoHTTP struct{ mock.Mock }

func (m *mockUserRepoHTTP) Create(ctx context.Context, u *domain.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *mockUserRepoHTTP) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	x, _ := args.Get(0).(*domain.User)
	return x, args.Error(1)
}

func (m *mockUserRepoHTTP) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	x, _ := args.Get(0).(*domain.User)
	return x, args.Error(1)
}

type mockTaskRepoHTTP struct{ mock.Mock }

func (m *mockTaskRepoHTTP) Save(ctx context.Context, t *domain.Task) error {
	args := m.Called(ctx, t)
	return args.Error(0)
}

func (m *mockTaskRepoHTTP) FindByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	args := m.Called(ctx, id)
	x, _ := args.Get(0).(*domain.Task)
	return x, args.Error(1)
}

func (m *mockTaskRepoHTTP) FindByUser(ctx context.Context, userID uuid.UUID, p usecase.TaskListParams) (usecase.TaskListResult, error) {
	args := m.Called(ctx, userID, p)
	r, _ := args.Get(0).(usecase.TaskListResult)
	return r, args.Error(1)
}

func (m *mockTaskRepoHTTP) UpdateStatus(ctx context.Context, id, userID uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	args := m.Called(ctx, id, userID, status)
	x, _ := args.Get(0).(*domain.Task)
	return x, args.Error(1)
}

func (m *mockTaskRepoHTTP) Delete(ctx context.Context, id, userID uuid.UUID) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

type mockPublisherHTTP struct{ mock.Mock }

func (m *mockPublisherHTTP) Publish(ctx context.Context, eventType string, payload any) (string, error) {
	args := m.Called(ctx, eventType, payload)
	return args.String(0), args.Error(1)
}

func (m *mockPublisherHTTP) TopicID() string { return "task-events" }

func mustHash(pw string) string {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func TestRouter_LoginSuccessAndListTasksWithJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := authinfra.NewJWTService("unit-test-secret-32-bytes-min!!!!!", time.Hour)
	uid := uuid.New()
	pass := "password123"
	userRepo := new(mockUserRepoHTTP)
	userRepo.On("FindByEmail", mock.Anything, "user@example.com").Return(&domain.User{
		ID:       uid,
		Email:    "user@example.com",
		Password: mustHash(pass),
		Name:     "U",
	}, nil)

	taskRepo := new(mockTaskRepoHTTP)
	taskRepo.On("FindByUser", mock.Anything, uid, mock.Anything).Return(usecase.TaskListResult{
		Tasks: nil,
		Total: 0,
	}, nil)

	authUC := usecase.NewAuthUseCase(userRepo, jwtSvc)
	pub := new(mockPublisherHTTP)
	pub.On("Publish", mock.Anything, mock.Anything, mock.Anything).Return("id", nil)
	taskUC := usecase.NewTaskUseCase(taskRepo, pub, slog.Default())

	r := NewRouter(authUC, taskUC, jwtSvc, []string{"http://localhost:5173"})

	body := map[string]string{"email": "user@example.com", "password": pass}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var loginOut struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &loginOut))
	require.NotEmpty(t, loginOut.Token)

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?page=1&limit=10", nil)
	req2.Header.Set("Authorization", "Bearer "+loginOut.Token)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)
	taskRepo.AssertCalled(t, "FindByUser", mock.Anything, uid, mock.Anything)
}

func TestRouter_TasksWithoutJWT_401(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := authinfra.NewJWTService("unit-test-secret-32-bytes-min!!!!!", time.Hour)
	userRepo := new(mockUserRepoHTTP)
	taskRepo := new(mockTaskRepoHTTP)
	authUC := usecase.NewAuthUseCase(userRepo, jwtSvc)
	pub := new(mockPublisherHTTP)
	taskUC := usecase.NewTaskUseCase(taskRepo, pub, slog.Default())
	r := NewRouter(authUC, taskUC, jwtSvc, []string{"*"})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	taskRepo.AssertNotCalled(t, "FindByUser", mock.Anything, mock.Anything, mock.Anything)
}

func TestRouter_RegisterDuplicateEmail_409(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := authinfra.NewJWTService("unit-test-secret-32-bytes-min!!!!!", time.Hour)
	userRepo := new(mockUserRepoHTTP)
	userRepo.On("Create", mock.Anything, mock.Anything).Return(domain.ErrEmailAlreadyExists)
	authUC := usecase.NewAuthUseCase(userRepo, jwtSvc)
	taskRepo := new(mockTaskRepoHTTP)
	pub := new(mockPublisherHTTP)
	taskUC := usecase.NewTaskUseCase(taskRepo, pub, slog.Default())
	r := NewRouter(authUC, taskUC, jwtSvc, []string{"*"})

	body := map[string]string{"email": "dup@example.com", "password": "password123", "name": "D"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestRouter_RegisterSuccess_201(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := authinfra.NewJWTService("unit-test-secret-32-bytes-min!!!!!", time.Hour)
	userRepo := new(mockUserRepoHTTP)
	userRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
		u := args.Get(1).(*domain.User)
		if u.ID == uuid.Nil {
			u.ID = uuid.New()
		}
	})
	authUC := usecase.NewAuthUseCase(userRepo, jwtSvc)
	taskRepo := new(mockTaskRepoHTTP)
	pub := new(mockPublisherHTTP)
	taskUC := usecase.NewTaskUseCase(taskRepo, pub, slog.Default())
	r := NewRouter(authUC, taskUC, jwtSvc, []string{"*"})

	raw, _ := json.Marshal(map[string]string{"email": "new@example.com", "password": "password123", "name": "N"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var out struct {
		Token string `json:"token"`
		User  struct {
			Email string `json:"email"`
			Name  string `json:"name"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	require.NotEmpty(t, out.Token)
	assert.Equal(t, "new@example.com", out.User.Email)
	assert.Equal(t, "N", out.User.Name)
}

func TestRouter_GetTask_200_and_403(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := authinfra.NewJWTService("unit-test-secret-32-bytes-min!!!!!", time.Hour)
	uid := uuid.New()
	tid := uuid.New()
	userRepo := new(mockUserRepoHTTP)
	taskRepo := new(mockTaskRepoHTTP)
	taskRepo.On("FindByID", mock.Anything, tid).Return(&domain.Task{
		ID: tid, UserID: uid, Title: "Mine", Description: "",
		Status: domain.TaskStatusTodo, Priority: domain.PriorityMedium,
	}, nil)
	authUC := usecase.NewAuthUseCase(userRepo, jwtSvc)
	pub := new(mockPublisherHTTP)
	taskUC := usecase.NewTaskUseCase(taskRepo, pub, slog.Default())
	r := NewRouter(authUC, taskUC, jwtSvc, []string{"*"})

	tok, err := jwtSvc.GenerateToken(uid, "u@example.com")
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+tid.String(), nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	other := uuid.New()
	tok2, err := jwtSvc.GenerateToken(other, "o@example.com")
	require.NoError(t, err)
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+tid.String(), nil)
	req2.Header.Set("Authorization", "Bearer "+tok2)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusForbidden, w2.Code)
}

func TestRouter_DeleteTask_204(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := authinfra.NewJWTService("unit-test-secret-32-bytes-min!!!!!", time.Hour)
	uid := uuid.New()
	tid := uuid.New()
	userRepo := new(mockUserRepoHTTP)
	taskRepo := new(mockTaskRepoHTTP)
	taskRepo.On("FindByID", mock.Anything, tid).Return(&domain.Task{ID: tid, UserID: uid}, nil)
	taskRepo.On("Delete", mock.Anything, tid, uid).Return(nil)
	authUC := usecase.NewAuthUseCase(userRepo, jwtSvc)
	pub := new(mockPublisherHTTP)
	taskUC := usecase.NewTaskUseCase(taskRepo, pub, slog.Default())
	r := NewRouter(authUC, taskUC, jwtSvc, []string{"*"})

	tok, err := jwtSvc.GenerateToken(uid, "u@example.com")
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/"+tid.String(), nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestRouter_ListTasks_Empty_200(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := authinfra.NewJWTService("unit-test-secret-32-bytes-min!!!!!", time.Hour)
	uid := uuid.New()
	userRepo := new(mockUserRepoHTTP)
	taskRepo := new(mockTaskRepoHTTP)
	taskRepo.On("FindByUser", mock.Anything, uid, mock.Anything).Return(usecase.TaskListResult{Tasks: nil, Total: 0}, nil)
	authUC := usecase.NewAuthUseCase(userRepo, jwtSvc)
	pub := new(mockPublisherHTTP)
	taskUC := usecase.NewTaskUseCase(taskRepo, pub, slog.Default())
	r := NewRouter(authUC, taskUC, jwtSvc, []string{"*"})

	tok, err := jwtSvc.GenerateToken(uid, "u@example.com")
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?page=1&limit=10", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var out usecase.TaskListOutput
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	assert.Len(t, out.Data, 0)
	assert.Equal(t, int64(0), out.Pagination.Total)
}
