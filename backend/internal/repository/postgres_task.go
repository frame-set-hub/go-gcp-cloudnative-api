package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
)

type PostgresTaskRepository struct {
	db *gorm.DB
}

func NewPostgresTaskRepository(db *gorm.DB) *PostgresTaskRepository {
	return &PostgresTaskRepository{db: db}
}

var _ usecase.TaskRepository = (*PostgresTaskRepository)(nil)

func (r *PostgresTaskRepository) Save(ctx context.Context, t *domain.Task) error {
	now := time.Now().UTC()
	m := taskModel{
		ID:          t.ID,
		UserID:      t.UserID,
		Title:       t.Title,
		Description: t.Description,
		Status:      string(t.Status),
		Priority:    string(t.Priority),
		DueDate:     t.DueDate,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	m.UpdatedAt = now
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	t.CreatedAt = m.CreatedAt
	t.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *PostgresTaskRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	var m taskModel
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return modelToTask(&m), nil
}

func (r *PostgresTaskRepository) FindByUser(ctx context.Context, userID uuid.UUID, p usecase.TaskListParams) (usecase.TaskListResult, error) {
	base := r.db.WithContext(ctx).Model(&taskModel{}).Where("user_id = ?", userID)
	if p.Status != nil {
		base = base.Where("status = ?", string(*p.Status))
	}
	if p.Priority != nil {
		base = base.Where("priority = ?", string(*p.Priority))
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return usecase.TaskListResult{}, err
	}

	orderCol := sortColumn(p.Sort)
	ord := "DESC"
	if strings.ToLower(p.Order) == "asc" {
		ord = "ASC"
	}

	dataQ := base.Session(&gorm.Session{})
	cursorMode := p.Cursor != nil && p.Sort == "created_at"

	if cursorMode {
		if ord == "DESC" {
			dataQ = dataQ.Where("(created_at, id) < (?::timestamptz, ?::uuid)", p.Cursor.CreatedAt, p.Cursor.ID)
		} else {
			dataQ = dataQ.Where("(created_at, id) > (?::timestamptz, ?::uuid)", p.Cursor.CreatedAt, p.Cursor.ID)
		}
		dataQ = dataQ.Order("created_at " + ord).Order("id " + ord).Limit(p.Limit + 1)
	} else {
		offset := (p.Page - 1) * p.Limit
		if offset < 0 {
			offset = 0
		}
		dataQ = dataQ.Order(orderCol + " " + ord).Order("id " + ord).Offset(offset).Limit(p.Limit)
	}

	var rows []taskModel
	if err := dataQ.Find(&rows).Error; err != nil {
		return usecase.TaskListResult{}, err
	}

	var next *usecase.TaskCursor
	if cursorMode && len(rows) > p.Limit {
		last := rows[p.Limit-1]
		next = &usecase.TaskCursor{CreatedAt: last.CreatedAt, ID: last.ID}
		rows = rows[:p.Limit]
	} else if !cursorMode && p.Sort == "created_at" && len(rows) > 0 {
		if int64(p.Page*p.Limit) < total {
			last := rows[len(rows)-1]
			next = &usecase.TaskCursor{CreatedAt: last.CreatedAt, ID: last.ID}
		}
	}

	tasks := make([]domain.Task, 0, len(rows))
	for i := range rows {
		tasks = append(tasks, *modelToTask(&rows[i]))
	}

	return usecase.TaskListResult{Tasks: tasks, Total: total, NextCursor: next}, nil
}

func sortColumn(s string) string {
	switch s {
	case "due_date":
		return "due_date"
	case "priority":
		return "priority"
	default:
		return "created_at"
	}
}

func (r *PostgresTaskRepository) UpdateStatus(ctx context.Context, id, userID uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	var m taskModel
	if err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&taskModel{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]any{"status": string(status), "updated_at": now})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, domain.ErrNotFound
	}
	m.Status = string(status)
	m.UpdatedAt = now
	return modelToTask(&m), nil
}

func (r *PostgresTaskRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&taskModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func modelToTask(m *taskModel) *domain.Task {
	st, _ := domain.ParseTaskStatus(m.Status)
	pr, _ := domain.ParseTaskPriority(m.Priority)
	return &domain.Task{
		ID:          m.ID,
		UserID:      m.UserID,
		Title:       m.Title,
		Description: m.Description,
		Status:      st,
		Priority:    pr,
		DueDate:     m.DueDate,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
