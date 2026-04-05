package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"
)

type TaskStatus = domain.TaskStatus
type TaskPriority = domain.TaskPriority

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
}

type TaskCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

type TaskListParams struct {
	Page     int
	Limit    int
	Status   *TaskStatus
	Priority *TaskPriority
	Sort     string
	Order    string
	Cursor   *TaskCursor
}

type TaskListResult struct {
	Tasks      []domain.Task
	Total      int64
	NextCursor *TaskCursor
}

type TaskRepository interface {
	Save(ctx context.Context, t *domain.Task) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	FindByUser(ctx context.Context, userID uuid.UUID, p TaskListParams) (TaskListResult, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, userID uuid.UUID, status domain.TaskStatus) (*domain.Task, error)
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}

type EventPublisher interface {
	Publish(ctx context.Context, eventType string, payload any) (messageID string, err error)
	// TopicID is the configured Pub/Sub topic name (or noop label in local dev) for API metadata.
	TopicID() string
}

type JWTService interface {
	GenerateToken(userID uuid.UUID, email string) (string, error)
	ValidateToken(token string) (userID uuid.UUID, email string, err error)
}
