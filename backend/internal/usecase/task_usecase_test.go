package usecase_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
)

type mockTaskRepo struct{ mock.Mock }

func (m *mockTaskRepo) Save(ctx context.Context, t *domain.Task) error {
	args := m.Called(ctx, t)
	return args.Error(0)
}

func (m *mockTaskRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	args := m.Called(ctx, id)
	x, _ := args.Get(0).(*domain.Task)
	return x, args.Error(1)
}

func (m *mockTaskRepo) FindByUser(ctx context.Context, userID uuid.UUID, p usecase.TaskListParams) (usecase.TaskListResult, error) {
	args := m.Called(ctx, userID, p)
	r, _ := args.Get(0).(usecase.TaskListResult)
	return r, args.Error(1)
}

func (m *mockTaskRepo) UpdateStatus(ctx context.Context, id, userID uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	args := m.Called(ctx, id, userID, status)
	x, _ := args.Get(0).(*domain.Task)
	return x, args.Error(1)
}

func (m *mockTaskRepo) Delete(ctx context.Context, id, userID uuid.UUID) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

type mockPub struct{ mock.Mock }

func (m *mockPub) Publish(ctx context.Context, eventType string, payload any) (string, error) {
	args := m.Called(ctx, eventType, payload)
	return args.String(0), args.Error(1)
}

func (m *mockPub) TopicID() string { return "task-events" }

func TestCreateTask_PublishesEvent(t *testing.T) {
	repo := new(mockTaskRepo)
	pub := new(mockPub)
	uc := usecase.NewTaskUseCase(repo, pub, slog.Default())
	uid := uuid.New()

	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil).Run(func(args mock.Arguments) {
		task := args.Get(1).(*domain.Task)
		task.CreatedAt = time.Now()
		task.UpdatedAt = task.CreatedAt
	})
	pub.On("Publish", mock.Anything, usecase.EventTaskCreated, mock.Anything).Return("mid", nil)

	dto, err := uc.CreateTask(context.Background(), uid, usecase.CreateTaskInput{Title: "Hello", Priority: "medium"})
	assert.NoError(t, err)
	assert.Equal(t, "Hello", dto.Title)
	pub.AssertCalled(t, "Publish", mock.Anything, usecase.EventTaskCreated, mock.Anything)
}

func TestCreateTask_InvalidTitle(t *testing.T) {
	repo := new(mockTaskRepo)
	pub := new(mockPub)
	uc := usecase.NewTaskUseCase(repo, pub, slog.Default())
	_, err := uc.CreateTask(context.Background(), uuid.New(), usecase.CreateTaskInput{Title: ""})
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
	repo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func TestUpdateTaskStatus_Forbidden(t *testing.T) {
	repo := new(mockTaskRepo)
	pub := new(mockPub)
	uc := usecase.NewTaskUseCase(repo, pub, slog.Default())
	uid := uuid.New()
	tid := uuid.New()
	repo.On("FindByID", mock.Anything, tid).Return(&domain.Task{ID: tid, UserID: uuid.New(), Status: domain.TaskStatusTodo}, nil)

	_, err := uc.UpdateTaskStatus(context.Background(), uid, tid, usecase.UpdateTaskStatusInput{Status: "done"})
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestDeleteTask_Success(t *testing.T) {
	repo := new(mockTaskRepo)
	pub := new(mockPub)
	uc := usecase.NewTaskUseCase(repo, pub, slog.Default())
	uid := uuid.New()
	tid := uuid.New()
	repo.On("FindByID", mock.Anything, tid).Return(&domain.Task{ID: tid, UserID: uid}, nil)
	repo.On("Delete", mock.Anything, tid, uid).Return(nil)
	err := uc.DeleteTask(context.Background(), uid, tid)
	assert.NoError(t, err)
}

func TestGetTask_SuccessAndForbidden(t *testing.T) {
	repo := new(mockTaskRepo)
	pub := new(mockPub)
	uc := usecase.NewTaskUseCase(repo, pub, slog.Default())
	uid := uuid.New()
	tid := uuid.New()
	repo.On("FindByID", mock.Anything, tid).Return(&domain.Task{
		ID: tid, UserID: uid, Title: "T", Status: domain.TaskStatusTodo, Priority: domain.PriorityMedium,
	}, nil)
	dto, err := uc.GetTask(context.Background(), uid, tid)
	assert.NoError(t, err)
	assert.Equal(t, "T", dto.Title)

	_, err = uc.GetTask(context.Background(), uuid.New(), tid)
	assert.ErrorIs(t, err, domain.ErrForbidden)
}
