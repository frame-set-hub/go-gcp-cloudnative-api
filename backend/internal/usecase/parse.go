package usecase

import "github.com/framest/go-gcp-cloudnative-api/backend/internal/domain"

func ParseTaskStatusQuery(s string) (TaskStatus, bool) {
	return domain.ParseTaskStatus(s)
}

func ParseTaskPriorityQuery(s string) (TaskPriority, bool) {
	return domain.ParseTaskPriority(s)
}
