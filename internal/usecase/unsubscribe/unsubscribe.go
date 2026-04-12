package unsubscribe

import (
	"context"

	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
	"github.com/umunevich/github-release-notification-api/internal/repository/persistent/repoerror"
)

type SubscriptionRepo interface {
	DeleteByToken(ctx context.Context, token string) error
}

type Unsubscribe struct {
	subRepo SubscriptionRepo
}

func New(subRepo SubscriptionRepo) *Unsubscribe {
	return &Unsubscribe{subRepo: subRepo}
}

func (uc *Unsubscribe) Execute(ctx context.Context, token string) error {
	if token == "" {
		return apperror.BadRequest("Empty token")
	}

	err := uc.subRepo.DeleteByToken(ctx, token)
	if err != nil {
		if err.Error() == repoerror.CodeNotFound {
			return apperror.NotFound("Token not found")
		}
		return apperror.Internal(err, "Failed to unsubscribe")
	}

	return nil
}
