package subscribe

import (
	"context"
	"net/mail"

	"github.com/google/uuid"
	"github.com/umunevich/github-release-notification-api/internal/entity"
	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
)

type RepositoryRepo interface {
	FindOrCreate(ctx context.Context, repo entity.Repository) (string, error)
}

type SubscriptionRepo interface {
	Create(ctx context.Context, sub entity.Subscription) error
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
		return apperror.BadRequest("Invalid email format")
	}

	owner, name, err := uc.parser.Parse(cmd.Repo)
	if err != nil {
		return apperror.BadRequest("Invalid repository format")
	}

	exists, err := uc.github.RepoExists(ctx, owner, name)
	if err != nil {
		return apperror.Internal(err, "Github api error")
	}
	if !exists {
		return apperror.NotFound("Repository not found on GitHub")
	}

	repoID, err := uc.repoRepo.FindOrCreate(ctx, entity.Repository{
		Owner: owner,
		Name:  name,
	})
	if err != nil {
		return apperror.Internal(err, "Failed to get or create repository")
	}

	existsSub, err := uc.subRepo.Exists(ctx, cmd.Email, repoID)
	if err != nil {
		return apperror.Internal(err, "Failed to check subscription")
	}
	if existsSub {
		return apperror.Conflict("Email already subscribed to this repository")
	}

	token := uuid.NewString()

	err = uc.subRepo.Create(ctx, entity.Subscription{
		Email:        cmd.Email,
		RepositoryId: repoID,
		Token:        token,
		Confirmed:    false,
	})
	if err != nil {
		return apperror.Internal(err, "Failed to create subscription")
	}

	if err := uc.mailer.SendConfirmation(cmd.Email, token); err != nil {
		return apperror.Internal(err, "Failed to send confirmation email")
	}

	return nil
}
