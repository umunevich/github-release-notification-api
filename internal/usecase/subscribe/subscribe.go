package subscribe

import (
	"context"
	"net/mail"

	"github.com/google/uuid"
	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
)

type RepositoryRepo interface {
	FindOrCreate(ctx context.Context, repo Repository) (string, error)
}

type SubscriptionRepo interface {
	Create(ctx context.Context, sub Subscription) error
	Exists(ctx context.Context, email, repoID string) (bool, error)
}

type GitHubAPI interface {
	RepoExists(ctx context.Context, owner, repo string) (bool, error)
}

type RepoParser interface {
	Parse(full string) (owner, name string, err error)
}

type Mailer interface {
	SendConfirmation(email, token string) error
}

type Repository struct {
	Owner       string
	Name        string
	LastSeenTag string
}

type Subscription struct {
	Email     string
	RepoID    string
	Token     string
	Confirmed bool
}

type Subscribe struct {
	repoRepo RepositoryRepo
	subRepo  SubscriptionRepo
	github   GitHubAPI
	parser   RepoParser
	mailer   Mailer
}

func NewSubscribe(
	repoRepo RepositoryRepo,
	subRepo SubscriptionRepo,
	github GitHubAPI,
	parser RepoParser,
	mailer Mailer,
) *Subscribe {
	return &Subscribe{
		repoRepo: repoRepo,
		subRepo:  subRepo,
		github:   github,
		parser:   parser,
		mailer:   mailer,
	}
}

type Command struct {
	Email string
	Repo  string
}

func (uc *Subscribe) Execute(ctx context.Context, cmd Command) error {
	if _, err := mail.ParseAddress(cmd.Email); err != nil {
		return apperror.BadRequest("invalid email format")
	}

	owner, name, err := uc.parser.Parse(cmd.Repo)
	if err != nil {
		return apperror.BadRequest("invalid repository format")
	}

	exists, err := uc.github.RepoExists(ctx, owner, name)
	if err != nil {
		return apperror.Internal(err, "github api error")
	}
	if !exists {
		return apperror.NotFound("repository not found")
	}

	repoID, err := uc.repoRepo.FindOrCreate(ctx, Repository{
		Owner: owner,
		Name:  name,
	})
	if err != nil {
		return apperror.Internal(err, "failed to get or create repository")
	}

	existsSub, err := uc.subRepo.Exists(ctx, cmd.Email, repoID)
	if err != nil {
		return apperror.Internal(err, "failed to check subscription")
	}
	if existsSub {
		return apperror.Conflict("already subscribed")
	}

	token := uuid.NewString()

	err = uc.subRepo.Create(ctx, Subscription{
		Email:     cmd.Email,
		RepoID:    repoID,
		Token:     token,
		Confirmed: false,
	})
	if err != nil {
		return apperror.Internal(err, "failed to create subscription")
	}

	if err := uc.mailer.SendConfirmation(cmd.Email, token); err != nil {
		return apperror.Internal(err, "failed to send confirmation email")
	}

	return nil
}
