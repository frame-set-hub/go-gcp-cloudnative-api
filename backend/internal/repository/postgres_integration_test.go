//go:build integration

package repository_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/repository"
	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
)

func TestPostgresTaskRepo_CursorAndCount(t *testing.T) {
	ctx := context.Background()

	pg, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("tasktest"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(time.Minute)),
	)
	require.NoError(t, err)
	defer func() { _ = pg.Terminate(ctx) }()

	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	require.NoError(t, repository.RunMigrations(dsn))

	db, err := gorm.Open(gormpostgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	userRepo := repository.NewPostgresUserRepository(db)
	taskRepo := repository.NewPostgresTaskRepository(db)
	uid := uuid.New()
	require.NoError(t, userRepo.Create(ctx, &domain.User{
		ID:       uid,
		Email:    "t@t.com",
		Name:     "T",
		Password: "x",
	}))

	for i := 0; i < 5; i++ {
		t0 := time.Now().UTC().Add(-time.Duration(i) * time.Minute)
		task := &domain.Task{
			ID:        uuid.New(),
			UserID:    uid,
			Title:     "task",
			Status:    domain.TaskStatusTodo,
			Priority:  domain.PriorityMedium,
			CreatedAt: t0,
			UpdatedAt: t0,
		}
		require.NoError(t, taskRepo.Save(context.Background(), task))
	}

	res, err := taskRepo.FindByUser(ctx, uid, usecase.TaskListParams{Page: 1, Limit: 2, Sort: "created_at", Order: "desc"})
	require.NoError(t, err)
	assert.Len(t, res.Tasks, 2)
	assert.Equal(t, int64(5), res.Total)
	require.NotNil(t, res.NextCursor)

	res2, err := taskRepo.FindByUser(ctx, uid, usecase.TaskListParams{
		Page: 1, Limit: 2, Sort: "created_at", Order: "desc", Cursor: res.NextCursor,
	})
	require.NoError(t, err)
	assert.Len(t, res2.Tasks, 2)
}

func TestPostgresList_UsesIndexScan(t *testing.T) {
	ctx := context.Background()
	pg, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("idxtest"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(time.Minute)),
	)
	require.NoError(t, err)
	defer func() { _ = pg.Terminate(ctx) }()

	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	require.NoError(t, repository.RunMigrations(dsn))

	db, err := gorm.Open(gormpostgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	userRepo := repository.NewPostgresUserRepository(db)
	taskRepo := repository.NewPostgresTaskRepository(db)
	uid := uuid.New()
	require.NoError(t, userRepo.Create(ctx, &domain.User{ID: uid, Email: "i@i.com", Name: "I", Password: "x"}))

	task := &domain.Task{
		ID: uuid.New(), UserID: uid, Title: "one", Status: domain.TaskStatusTodo,
		Priority: domain.PriorityHigh, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	require.NoError(t, taskRepo.Save(ctx, task))

	rows, err := db.Raw(`EXPLAIN SELECT id FROM tasks WHERE user_id = ? AND status = ? ORDER BY created_at DESC, id DESC LIMIT 10`,
		uid, string(domain.TaskStatusTodo)).Rows()
	require.NoError(t, err)
	defer rows.Close()

	var b strings.Builder
	for rows.Next() {
		var line string
		require.NoError(t, rows.Scan(&line))
		b.WriteString(line)
		b.WriteByte('\n')
	}
	lower := strings.ToLower(b.String())
	assert.True(t, strings.Contains(lower, "index") || strings.Contains(lower, "bitmap"),
		"expected index use, plan:\n%s", b.String())
}
