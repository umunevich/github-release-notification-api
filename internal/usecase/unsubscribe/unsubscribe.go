package unsubscribe

import (
	"context"

	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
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
		return apperror.BadRequest("empty token")
	}

	err := uc.subRepo.DeleteByToken(ctx, token)
	if err != nil {
		if err.Error() == "subscription not found" {
			return apperror.NotFound("token not found")
		}
		return apperror.Internal(err, "failed to unsubscribe")
	}

	return nil
}
