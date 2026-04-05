package usecase

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"
)

const (
	EventTaskCreated       = "task.created"
	EventTaskStatusChanged = "task.status_changed"
)

type TaskUseCase struct {
	tasks  TaskRepository
	events EventPublisher
	logger *slog.Logger
}

func NewTaskUseCase(tasks TaskRepository, events EventPublisher, logger *slog.Logger) *TaskUseCase {
	if logger == nil {
		logger = slog.Default()
	}
	return &TaskUseCase{tasks: tasks, events: events, logger: logger}
}

func (t *TaskUseCase) CreateTask(ctx context.Context, userID uuid.UUID, in CreateTaskInput) (*TaskDTO, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 500 {
		return nil, domain.ErrInvalidInput
	}
	priority := domain.PriorityMedium
	if in.Priority != "" {
		p, ok := domain.ParseTaskPriority(in.Priority)
		if !ok {
			return nil, domain.ErrInvalidInput
		}
		priority = p
	}

	now := time.Now().UTC()
	task := &domain.Task{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       title,
		Description: in.Description,
		Status:      domain.TaskStatusTodo,
		Priority:    priority,
		DueDate:     in.DueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := t.tasks.Save(ctx, task); err != nil {
		return nil, err
	}

	t.publishTaskEvent(ctx, EventTaskCreated, map[string]any{
		"event_type": EventTaskCreated,
		"task_id":    task.ID.String(),
		"user_id":    userID.String(),
		"status":     string(task.Status),
	})

	dto := TaskToDTO(task)
	return &dto, nil
}

func (t *TaskUseCase) GetTask(ctx context.Context, userID, taskID uuid.UUID) (*TaskDTO, error) {
	task, err := t.tasks.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.UserID != userID {
		return nil, domain.ErrForbidden
	}
	dto := TaskToDTO(task)
	return &dto, nil
}

func (t *TaskUseCase) ListTasks(ctx context.Context, userID uuid.UUID, p TaskListParams) (*TaskListOutput, error) {
	if p.Limit <= 0 {
		p.Limit = 20
	}
	if p.Limit > 100 {
		p.Limit = 100
	}
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.Sort == "" {
		p.Sort = "created_at"
	}
	if p.Order == "" {
		p.Order = "desc"
	}

	res, err := t.tasks.FindByUser(ctx, userID, p)
	if err != nil {
		return nil, err
	}

	data := make([]TaskDTO, 0, len(res.Tasks))
	for i := range res.Tasks {
		data = append(data, TaskToDTO(&res.Tasks[i]))
	}

	totalPages := 0
	if res.Total > 0 {
		totalPages = int(res.Total) / p.Limit
		if int(res.Total)%p.Limit != 0 {
			totalPages++
		}
		if totalPages < 1 {
			totalPages = 1
		}
	}

	out := &TaskListOutput{
		Data: data,
		Pagination: PaginationDTO{
			Page:       p.Page,
			Limit:      p.Limit,
			Total:      res.Total,
			TotalPages: totalPages,
		},
	}
	if res.NextCursor != nil {
		out.Pagination.NextCursor = encodeCursor(res.NextCursor)
	}
	return out, nil
}

func encodeCursor(c *TaskCursor) string {
	if c == nil {
		return ""
	}
	// opaque: base64 would be in handler or pkg; keep simple string for POC
	return c.ID.String() + "|" + c.CreatedAt.UTC().Format(time.RFC3339Nano)
}

func (t *TaskUseCase) UpdateTaskStatus(ctx context.Context, userID, taskID uuid.UUID, in UpdateTaskStatusInput) (*TaskDTO, error) {
	st, ok := domain.ParseTaskStatus(in.Status)
	if !ok {
		return nil, domain.ErrInvalidInput
	}

	old, err := t.tasks.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if old.UserID != userID {
		return nil, domain.ErrForbidden
	}

	updated, err := t.tasks.UpdateStatus(ctx, taskID, userID, st)
	if err != nil {
		return nil, err
	}

	prev := string(old.Status)
	t.publishTaskEvent(ctx, EventTaskStatusChanged, map[string]any{
		"event_type": EventTaskStatusChanged,
		"task_id":    updated.ID.String(),
		"user_id":    userID.String(),
		"old_status": prev,
		"new_status": string(updated.Status),
	})

	dto := TaskToDTO(updated)
	return &dto, nil
}

func (t *TaskUseCase) DeleteTask(ctx context.Context, userID, taskID uuid.UUID) error {
	task, err := t.tasks.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task.UserID != userID {
		return domain.ErrForbidden
	}
	return t.tasks.Delete(ctx, taskID, userID)
}

func (t *TaskUseCase) PublishDemo(ctx context.Context, userID uuid.UUID, in PublishDemoInput) (*PublishDemoOutput, error) {
	msg := strings.TrimSpace(in.Message)
	if msg == "" {
		msg = "demo"
	}
	payload := map[string]any{
		"event_type": "demo.manual",
		"user_id":    userID.String(),
		"message":    msg,
	}
	id, err := t.events.Publish(ctx, "demo.manual", payload)
	if err != nil {
		return nil, err
	}
	return &PublishDemoOutput{
		Status:    "published",
		MessageID: id,
		Topic:     t.events.TopicID(),
	}, nil
}

func (t *TaskUseCase) publishTaskEvent(ctx context.Context, eventType string, payload map[string]any) (string, error) {
	id, err := t.events.Publish(ctx, eventType, payload)
	if err != nil {
		t.logger.Warn("pubsub publish failed", "event", eventType, "err", err)
	}
	return id, err
}
