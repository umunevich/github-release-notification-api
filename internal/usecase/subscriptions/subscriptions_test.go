package subscriptions

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockRepo struct {
	result []SubscriptionDTO
	err    error
}

func (m *mockRepo) GetByEmail(ctx context.Context, email string) ([]SubscriptionDTO, error) {
	return m.result, m.err
}

func TestGetSubscriptions_Success(t *testing.T) {
	repo := &mockRepo{
		result: []SubscriptionDTO{
			{
				Email:       "test@example.com",
				Repo:        "golang/go",
				Confirmed:   true,
				LastSeenTag: "v1.0.0",
			},
		},
	}

	uc := New(repo)

	res, err := uc.Execute(context.Background(), "test@example.com")

	require.NoError(t, err)
	require.Len(t, res, 1)
	require.Equal(t, "golang/go", res[0].Repo)
}

func TestGetSubscriptions_InvalidEmail(t *testing.T) {
	repo := &mockRepo{}
	uc := New(repo)

	res, err := uc.Execute(context.Background(), "invalid-email")

	require.Error(t, err)
	require.Nil(t, res)
	assert.Error(t, err)
}

func TestGetSubscriptions_RepoError(t *testing.T) {
	repo := &mockRepo{
		err: errors.New("db error"),
	}

	uc := New(repo)

	res, err := uc.Execute(context.Background(), "test@example.com")

	require.Error(t, err)
	require.Nil(t, res)
	assert.Error(t, err)
}
