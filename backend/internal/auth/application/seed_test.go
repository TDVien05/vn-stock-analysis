package application

import (
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestEnsureAdminIsIdempotent(t *testing.T) {
	svc, _ := newTestService(t)
	created, err := svc.EnsureAdmin(context.Background(), "admin@example.com", "x", "Admin")
	require.NoError(t, err)
	assert.False(t, created)
}
