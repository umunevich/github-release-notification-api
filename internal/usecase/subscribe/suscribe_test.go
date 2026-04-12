package subscribe

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/umunevich/github-release-notification-api/internal/entity"
)

type repoMock struct{ mock.Mock }

func (m *repoMock) FindOrCreate(ctx context.Context, repo entity.Repository) (string, error) {
	args := m.Called(ctx, repo)
	return args.String(0), args.Error(1)
}

type subRepoMock struct{ mock.Mock }

func (m *subRepoMock) Exists(ctx context.Context, email, repoID string) (bool, error) {
	args := m.Called(ctx, email, repoID)
	return args.Bool(0), args.Error(1)
}

func (m *subRepoMock) Create(ctx context.Context, sub entity.Subscription) error {
	args := m.Called(ctx, sub)
	return args.Error(0)
}

type githubMock struct{ mock.Mock }

func (m *githubMock) RepoExists(ctx context.Context, owner, repo string) (bool, error) {
	args := m.Called(ctx, owner, repo)
	return args.Bool(0), args.Error(1)
}

type parserMock struct{ mock.Mock }

func (m *parserMock) Parse(full string) (string, string, error) {
	args := m.Called(full)
	return args.String(0), args.String(1), args.Error(2)
}

type mailerMock struct{ mock.Mock }

func (m *mailerMock) SendConfirmation(email, token string) error {
	args := m.Called(email, token)
	return args.Error(0)
}

func TestSubscribe_Success(t *testing.T) {
	repo := new(repoMock)
	subRepo := new(subRepoMock)
	github := new(githubMock)
	parser := new(parserMock)
	mailer := new(mailerMock)

	uc := NewSubscribe(repo, subRepo, github, parser, mailer)

	parser.On("Parse", "golang/go").Return("golang", "go", nil)
	github.On("RepoExists", mock.Anything, "golang", "go").Return(true, nil)
	repo.On("FindOrCreate", mock.Anything, mock.Anything).Return("repo-id", nil)
	subRepo.On("Exists", mock.Anything, "test@mail.com", "repo-id").Return(false, nil)
	subRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	mailer.On("SendConfirmation", "test@mail.com", mock.Anything).Return(nil)

	err := uc.Execute(context.Background(), Command{
		Email: "test@mail.com",
		Repo:  "golang/go",
	})

	assert.NoError(t, err)
}

func TestSubscribe_InvalidEmail(t *testing.T) {
	uc := NewSubscribe(nil, nil, nil, nil, nil)

	err := uc.Execute(context.Background(), Command{
		Email: "bad-email",
		Repo:  "golang/go",
	})

	assert.Error(t, err)
}

func TestSubscribe_AlreadyExists(t *testing.T) {
	repo := new(repoMock)
	subRepo := new(subRepoMock)
	github := new(githubMock)
	parser := new(parserMock)
	mailer := new(mailerMock)

	uc := NewSubscribe(repo, subRepo, github, parser, mailer)

	parser.On("Parse", "golang/go").Return("golang", "go", nil)
	github.On("RepoExists", mock.Anything, "golang", "go").Return(true, nil)
	repo.On("FindOrCreate", mock.Anything, mock.Anything).Return("repo-id", nil)
	subRepo.On("Exists", mock.Anything, "test@mail.com", "repo-id").Return(true, nil)

	err := uc.Execute(context.Background(), Command{
		Email: "test@mail.com",
		Repo:  "golang/go",
	})

	assert.Error(t, err)
}
