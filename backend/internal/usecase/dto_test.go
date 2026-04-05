package usecase

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthOutput_JSONKeys_matchFrontendContract(t *testing.T) {
	out := AuthOutput{
		Token: "jwt",
		User: UserDTO{
			ID:        uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
			Email:     "a@b.com",
			Name:      "A",
			CreatedAt: time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC),
		},
	}
	raw, err := json.Marshal(out)
	require.NoError(t, err)

	var m map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &m))
	_, hasToken := m["token"]
	_, hasUser := m["user"]
	assert.True(t, hasToken, "JSON must use lowercase token (frontend AuthResponse)")
	assert.True(t, hasUser, "JSON must use lowercase user (frontend AuthResponse)")
	_, bad := m["Token"]
	assert.False(t, bad)
}
