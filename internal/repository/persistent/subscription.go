package persistent

import (
	"context"
	"errors"
	"fmt"

	"github.com/umunevich/github-release-notification-api/internal/entity"
	"github.com/umunevich/github-release-notification-api/internal/usecase/subscribe"
	"github.com/umunevich/github-release-notification-api/pkg/postgres"
)

var ErrNotFound = errors.New("not found")

type Subscription struct {
	Email     string
	RepoID    string
	Token     string
	Confirmed bool
}

type SubscriptionRepo struct {
	pg *postgres.Postgres
}

func NewSubscriptionRepo(pg *postgres.Postgres) *SubscriptionRepo {
	return &SubscriptionRepo{pg: pg}
}

func (r *SubscriptionRepo) Create(ctx context.Context, sub subscribe.Subscription) error {
	query := `
		INSERT INTO subscriptions (email, repository_id, token, confirmed)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.pg.Pool.Exec(ctx, query,
		sub.Email,
		sub.RepoID,
		sub.Token,
		sub.Confirmed,
	)
	if err != nil {
		return fmt.Errorf("SubscriptionRepo.Create: %w", err)
	}

	return nil
}

func (r *SubscriptionRepo) Exists(ctx context.Context, email, repoID string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM subscriptions
			WHERE email = $1 AND repository_id = $2
		)
	`

	var exists bool
	err := r.pg.Pool.QueryRow(ctx, query, email, repoID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("SubscriptionRepo.Exists: %w", err)
	}

	return exists, nil
}

func (r *SubscriptionRepo) ConfirmByToken(ctx context.Context, token string) error {
	query := `
		UPDATE subscriptions
		SET confirmed = TRUE
		WHERE token = $1
	`

	cmd, err := r.pg.Pool.Exec(ctx, query, token)
	if err != nil {
		return fmt.Errorf("SubscriptionRepo.ConfirmByToken: %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *SubscriptionRepo) DeleteByToken(ctx context.Context, token string) error {
	query := `
		DELETE FROM subscriptions
		WHERE token = $1
	`

	cmd, err := r.pg.Pool.Exec(ctx, query, token)
	if err != nil {
		return fmt.Errorf("SubscriptionRepo.DeleteByToken: %w", err)
	}

	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *SubscriptionRepo) GetByEmail(ctx context.Context, email string) ([]entity.Subscription, error) {
	query := `
		SELECT s.email, s.repository_id, s.token, s.confirmed,
		       r.owner, r.name
		FROM subscriptions s
		JOIN repositories r ON r.id = s.repository_id
		WHERE s.email = $1 AND s.confirmed = true
	`

	rows, err := r.pg.Pool.Query(ctx, query, email)
	if err != nil {
		return nil, fmt.Errorf("SubscriptionRepo.GetByEmail: %w", err)
	}
	defer rows.Close()

	var subs []entity.Subscription

	for rows.Next() {
		var sub entity.Subscription
		var owner, name string

		err := rows.Scan(
			&sub.Email,
			&sub.RepoID,
			&sub.Token,
			&sub.Confirmed,
			&owner,
			&name,
		)
		if err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}

		subs = append(subs, sub)
	}

	return subs, nil
}

func (r *SubscriptionRepo) GetConfirmedByRepo(ctx context.Context, repoID string) ([]entity.Subscription, error) {
	query := `
		SELECT email, repository_id, token, confirmed
		FROM subscriptions
		WHERE repository_id = $1 AND confirmed = true
	`

	rows, err := r.pg.Pool.Query(ctx, query, repoID)
	if err != nil {
		return nil, fmt.Errorf("SubscriptionRepo.GetConfirmedByRepo: %w", err)
	}
	defer rows.Close()

	var subs []entity.Subscription

	for rows.Next() {
		var sub entity.Subscription

		err := rows.Scan(
			&sub.Email,
			&sub.RepoID,
			&sub.Token,
			&sub.Confirmed,
		)
		if err != nil {
			return nil, fmt.Errorf("SubscriptionRepo scan: %w", err)
		}

		subs = append(subs, sub)
	}

	return subs, nil
}
