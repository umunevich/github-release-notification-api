package subscriptions

import (
	"context"
	"net/mail"

	"github.com/umunevich/github-release-notification-api/internal/entity/apperror"
)

type SubscriptionDTO struct {
	Email       string `json:"email"`
	Repo        string `json:"repo"`
	Confirmed   bool   `json:"confirmed"`
	LastSeenTag string `json:"last_seen_tag"`
}

type SubscriptionRepo interface {
	GetByEmail(ctx context.Context, email string) ([]SubscriptionDTO, error)
}

type GetSubscriptions struct {
	subRepo SubscriptionRepo
}

func New(subRepo SubscriptionRepo) *GetSubscriptions {
	return &GetSubscriptions{subRepo: subRepo}
}

func (uc *GetSubscriptions) Execute(ctx context.Context, email string) ([]SubscriptionDTO, error) {
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, apperror.BadRequest("Invalid email")
	}

	subs, err := uc.subRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, apperror.Internal(err, "Failed to get subscriptions")
	}

	return subs, nil
}
