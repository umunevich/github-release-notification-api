package persistent

import (
	"context"
	"fmt"

	"github.com/umunevich/github-release-notification-api/internal/entity"
	"github.com/umunevich/github-release-notification-api/internal/repository/persistent/repoerror"
	"github.com/umunevich/github-release-notification-api/internal/usecase/subscriptions"
	"github.com/umunevich/github-release-notification-api/pkg/postgres"
)

type SubscriptionRepo struct {
	pg *postgres.Postgres
}

func NewSubscriptionRepo(pg *postgres.Postgres) *SubscriptionRepo {
	return &SubscriptionRepo{pg: pg}
}

func (r *SubscriptionRepo) Create(ctx context.Context, sub entity.Subscription) error {
	query := `
		INSERT INTO subscriptions (email, repository_id, token, confirmed)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.pg.Pool.Exec(ctx, query,
		sub.Email,
		sub.RepositoryId,
		sub.Token,
		sub.Confirmed,
	)
	if err != nil {
		return repoerror.NotCreated(err, "SubscriptionRepo.Create")
	}

	return nil
}

func (r *SubscriptionRepo) Exists(ctx context.Context, email, repoId string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM subscriptions
			WHERE email = $1 AND repository_id = $2
		)
	`

	var exists bool
	err := r.pg.Pool.QueryRow(ctx, query, email, repoId).Scan(&exists)
	if err != nil {
		return false, repoerror.NotSelected(err, "SubscriptionRepo.Exists")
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
		return repoerror.NotUpdated(err, "SubscriptionRepo.ConfirmByToken")
	}

	if cmd.RowsAffected() == 0 {
		return repoerror.NotFound("subscription not found")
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
		return repoerror.NotFound("subscription not found")
	}

	return nil
}

func (r *SubscriptionRepo) GetByEmail(ctx context.Context, email string) ([]subscriptions.SubscriptionDTO, error) {
	query := `
		SELECT 
			s.email,
			(r.owner || '/' || r.name) AS repo,
			s.confirmed,
			r.last_seen_tag
		FROM subscriptions s
		JOIN repositories r ON r.id = s.repository_id
		WHERE s.email = $1 AND s.confirmed = true
	`

	rows, err := r.pg.Pool.Query(ctx, query, email)
	if err != nil {
		return nil, repoerror.NotSelected(err, "SubscriptionRepo.GetByEmail")
	}
	defer rows.Close()

	var subs []subscriptions.SubscriptionDTO

	for rows.Next() {
		var sub subscriptions.SubscriptionDTO

		type SubscriptionDTO struct {
			Email       string
			Repo        string
			Confirmed   bool
			LastSeenTag string
		}

		err := rows.Scan(
			&sub.Email,
			&sub.Repo,
			&sub.Confirmed,
			&sub.LastSeenTag,
		)
		if err != nil {
			return nil, repoerror.ScanIssue(err, "SubscriptionRepo.GetByEmail")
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
		return nil, repoerror.NotSelected(err, "SubscriptionRepo.GetConfirmedByRepo")
	}
	defer rows.Close()

	var subs []entity.Subscription

	for rows.Next() {
		var sub entity.Subscription

		err := rows.Scan(
			&sub.Email,
			&sub.RepositoryId,
			&sub.Token,
			&sub.Confirmed,
		)
		if err != nil {
			return nil, repoerror.ScanIssue(err, "SubscriptionRepo.GetConfirmedByRepo")
		}

		subs = append(subs, sub)
	}

	return subs, nil
}
