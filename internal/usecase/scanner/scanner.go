package scanner

import (
	"context"
	"fmt"
	"time"

	"github.com/umunevich/github-release-notification-api/internal/entity"
	"github.com/umunevich/github-release-notification-api/pkg/logger"
)

type RepositoryRepo interface {
	GetAll(ctx context.Context) ([]entity.Repository, error)
	UpdateLastSeen(ctx context.Context, id, tag string) error
}

type SubscriptionRepo interface {
	GetConfirmedByRepo(ctx context.Context, repoID string) ([]entity.Subscription, error)
}

type GitHubAPI interface {
	GetLatestRelease(ctx context.Context, owner, repo string) (string, error)
}

type Mailer interface {
	SendRelease(email, repo, tag string) error
}

type Scanner struct {
	repoRepo RepositoryRepo
	subRepo  SubscriptionRepo
	github   GitHubAPI
	mailer   Mailer
	logger   logger.ZapLogger
	interval time.Duration
}

func New(
	repoRepo RepositoryRepo,
	subRepo SubscriptionRepo,
	github GitHubAPI,
	mailer Mailer,
	logger logger.ZapLogger,
	interval time.Duration,
) *Scanner {
	return &Scanner{
		repoRepo: repoRepo,
		subRepo:  subRepo,
		github:   github,
		mailer:   mailer,
		logger:   logger,
		interval: interval,
	}
}

func (s *Scanner) Start(ctx context.Context) {
	s.logger.Info("scanner started")

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		s.runOnce(ctx)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Scanner) runOnce(ctx context.Context) {
	repos, err := s.repoRepo.GetAll(ctx)
	if err != nil {
		s.logger.Error("failed to load repositories", logger.Err(err))
		return
	}

	for _, repo := range repos {
		// isolate each repo so one failure doesn't break the loop
		if err := s.processRepo(ctx, repo); err != nil {
			s.logger.Error("repo processing failed",
				logger.String("owner", repo.Owner),
				logger.String("name", repo.Name),
				logger.Err(err),
			)
		}
	}
}

func (s *Scanner) processRepo(ctx context.Context, repo entity.Repository) error {
	tag, err := s.github.GetLatestRelease(ctx, repo.Owner, repo.Name)
	if err != nil {
		return fmt.Errorf("github fetch: %w", err)
	}

	// no releases yet
	if tag == "" {
		return nil
	}

	// no change
	if tag == repo.LastSeenTag {
		return nil
	}

	s.logger.Info("new release detected",
		logger.String("repo", repo.Owner+"/"+repo.Name),
		logger.String("tag", tag),
	)

	subs, err := s.subRepo.GetConfirmedByRepo(ctx, repo.Id)
	if err != nil {
		return fmt.Errorf("load subscribers: %w", err)
	}

	for _, sub := range subs {
		if err := s.mailer.SendRelease(sub.Email, repo.Owner+"/"+repo.Name, tag); err != nil {
			s.logger.Error("failed to send release email",
				logger.String("email", sub.Email),
				logger.Err(err),
			)
		}
	}

	if err := s.repoRepo.UpdateLastSeen(ctx, repo.Id, tag); err != nil {
		return fmt.Errorf("update last seen: %w", err)
	}

	return nil
}
