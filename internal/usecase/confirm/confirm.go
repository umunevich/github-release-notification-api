package confirm

import (
	"context"

	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
)

type RepositoryRepo interface {
	FindOrCreate(ctx context.Context, repo Repository) (string, error)
}

type SubscriptionRepo interface {
	ConfirmByToken(ctx context.Context, token string) error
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

type Confirm struct {
	repoRepo RepositoryRepo
	subRepo  SubscriptionRepo
	parser   RepoParser
	mailer   Mailer
}

func New(
	subRepo SubscriptionRepo,
	parser RepoParser,
	mailer Mailer,
) *Confirm {
	return &Confirm{
		subRepo: subRepo,
		parser:  parser,
		mailer:  mailer,
	}
}

func (uc *Confirm) Execute(ctx context.Context, token string) error {
	if token == "" {
		return apperror.BadRequest("empty token")
	}

	err := uc.subRepo.ConfirmByToken(ctx, token)
	if err != nil {
		if err.Error() == "subscription not found" {
			return apperror.NotFound("token not found")
		}
		return apperror.Internal(err, "failed to confirm subscription")
	}

	return nil
}
