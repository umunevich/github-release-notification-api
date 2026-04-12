package confirm

import (
	"context"

	"github.com/google/uuid"
	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
	"github.com/umunevich/github-release-notification-api/internal/repository/persistent/repoerror"
)

type SubscriptionRepo interface {
	ConfirmByToken(ctx context.Context, token string) error
}

type Confirm struct {
	subRepo SubscriptionRepo
}

func New(subRepo SubscriptionRepo) *Confirm {
	return &Confirm{
		subRepo: subRepo,
	}
}

func (uc *Confirm) Execute(ctx context.Context, token string) error {
	if token == "" {
		return apperror.BadRequest("Empty token")
	}

	if err := uuid.Validate(token); err != nil {
		return apperror.BadRequest("Invalid token")
	}

	err := uc.subRepo.ConfirmByToken(ctx, token)
	if err != nil {
		if err.Error() == repoerror.CodeNotFound {
			return apperror.NotFound("Token not found")
		}
		return apperror.Internal(err, "Failed to confirm subscription")
	}

	return nil
}
