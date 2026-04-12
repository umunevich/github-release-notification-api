package unsubscribe

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umunevich/github-release-notification-api/internal/repository/persistent/repoerror"
)

type mockRepo struct {
	err error
}

func (m *mockRepo) DeleteByToken(ctx context.Context, token string) error {
	return m.err
}

func TestUnsubscribe_Success(t *testing.T) {
	repo := &mockRepo{}
	uc := New(repo)

	err := uc.Execute(context.Background(), "some-token")

	require.NoError(t, err)
}

func TestUnsubscribe_EmptyToken(t *testing.T) {
	repo := &mockRepo{}
	uc := New(repo)

	err := uc.Execute(context.Background(), "")

	assert.Error(t, err)
}

func TestUnsubscribe_NotFound(t *testing.T) {
	repo := &mockRepo{
		err: errors.New(repoerror.CodeNotFound),
	}
	uc := New(repo)

	err := uc.Execute(context.Background(), "some-token")

	assert.Error(t, err)
}

func TestUnsubscribe_InternalError(t *testing.T) {
	repo := &mockRepo{
		err: errors.New("db error"),
	}
	uc := New(repo)

	err := uc.Execute(context.Background(), "some-token")

	assert.Error(t, err)
}
