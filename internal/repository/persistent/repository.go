package persistent

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/umunevich/github-release-notification-api/internal/entity"
	usecase "github.com/umunevich/github-release-notification-api/internal/usecase/subscribe"
	"github.com/umunevich/github-release-notification-api/pkg/postgres"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pg *postgres.Postgres) *Repository {
	return &Repository{
		pool: pg.Pool,
	}
}

type Repo struct {
	ID          string
	Owner       string
	Name        string
	LastSeenTag string
}

func (r *Repository) GetID(ctx context.Context, owner, name string) (string, error) {
	query := `
		SELECT id
		FROM repositories
		WHERE owner = $1 AND name = $2
	`

	var id string
	err := r.pool.QueryRow(ctx, query, owner, name).Scan(&id)

	if err != nil {
		if err == pgx.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("Repository.GetID: %w", err)
	}

	return id, nil
}

func (r *Repository) FindOrCreate(ctx context.Context, repo usecase.Repository) (string, error) {
	id, err := r.GetID(ctx, repo.Owner, repo.Name)
	if err != nil {
		return "", err
	}

	if id != "" {
		return id, nil
	}

	return r.Create(ctx, repo)
}

func (r *Repository) Create(ctx context.Context, repo usecase.Repository) (string, error) {
	query := `
		INSERT INTO repositories (owner, name, last_seen_tag)
		VALUES ($1, $2, $3)
		ON CONFLICT (owner, name)
		DO UPDATE SET last_seen_tag = EXCLUDED.last_seen_tag
		RETURNING id
	`

	var id string
	err := r.pool.QueryRow(ctx, query,
		repo.Owner,
		repo.Name,
		repo.LastSeenTag,
	).Scan(&id)

	if err != nil {
		return "", fmt.Errorf("Repository.Create: %w", err)
	}

	return id, nil
}

func (r *Repository) GetAll(ctx context.Context) ([]entity.Repository, error) {
	query := `
		SELECT id, owner, name, last_seen_tag
		FROM repositories
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("Repository.GetAll: %w", err)
	}
	defer rows.Close()

	var repos []entity.Repository

	for rows.Next() {
		var repo entity.Repository

		err := rows.Scan(&repo.Id, &repo.Owner, &repo.Name, &repo.LastSeenTag)
		if err != nil {
			return nil, fmt.Errorf("Repository.GetAll scan: %w", err)
		}

		// optionally store id if your struct has it
		repos = append(repos, repo)
	}

	return repos, nil
}

func (r *Repository) UpdateLastSeen(ctx context.Context, id, tag string) error {
	query := `
		UPDATE repositories
		SET last_seen_tag = $1
		WHERE id = $2
	`

	_, err := r.pool.Exec(ctx, query, tag, id)
	if err != nil {
		return fmt.Errorf("Repository.UpdateLastSeen: %w", err)
	}

	return nil
}
