package confirm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umunevich/github-release-notification-api/internal/repository/persistent/repoerror"
	"github.com/umunevich/github-release-notification-api/internal/usecase/confirm"
)

type mockSubRepo struct {
	confirmFn func(ctx context.Context, token string) error
}

func (m *mockSubRepo) ConfirmByToken(ctx context.Context, token string) error {
	return m.confirmFn(ctx, token)
}

func TestConfirm_EmptyToken(t *testing.T) {
	uc := confirm.New(&mockSubRepo{})

	err := uc.Execute(context.Background(), "")

	assert.Error(t, err)
}

func TestConfirm_InvalidToken(t *testing.T) {
	uc := confirm.New(&mockSubRepo{})

	err := uc.Execute(context.Background(), "not-a-uuid")

	assert.Error(t, err)
}

func TestConfirm_NotFound(t *testing.T) {
	repo := &mockSubRepo{
		confirmFn: func(ctx context.Context, token string) error {
			return errors.New(repoerror.CodeNotFound)
		},
	}

	uc := confirm.New(repo)

	err := uc.Execute(context.Background(), "550e8400-e29b-41d4-a716-446655440000")

	assert.Error(t, err)
}

func TestConfirm_InternalError(t *testing.T) {
	repo := &mockSubRepo{
		confirmFn: func(ctx context.Context, token string) error {
			return errors.New("db down")
		},
	}

	uc := confirm.New(repo)

	err := uc.Execute(context.Background(), "550e8400-e29b-41d4-a716-446655440000")

	assert.Error(t, err)
}

func TestConfirm_Success(t *testing.T) {
	called := false

	repo := &mockSubRepo{
		confirmFn: func(ctx context.Context, token string) error {
			called = true
			return nil
		},
	}

	uc := confirm.New(repo)

	err := uc.Execute(context.Background(), "550e8400-e29b-41d4-a716-446655440000")

	require.NoError(t, err)
	require.True(t, called)
}
