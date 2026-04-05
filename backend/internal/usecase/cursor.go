package usecase

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

func ParseTaskCursor(s string) (*TaskCursor, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, true
	}
	parts := strings.SplitN(s, "|", 2)
	if len(parts) != 2 {
		return nil, false
	}
	id, err := uuid.Parse(parts[0])
	if err != nil {
		return nil, false
	}
	ts, err := time.Parse(time.RFC3339Nano, parts[1])
	if err != nil {
		return nil, false
	}
	return &TaskCursor{ID: id, CreatedAt: ts.UTC()}, true
}
