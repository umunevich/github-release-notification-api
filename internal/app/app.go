package app

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/umunevich/github-release-notification-api/config"
	"github.com/umunevich/github-release-notification-api/internal/controller/restapi"
	"github.com/umunevich/github-release-notification-api/internal/entity"
	"github.com/umunevich/github-release-notification-api/internal/repository/persistent"
	"github.com/umunevich/github-release-notification-api/internal/repository/webapi"
	"github.com/umunevich/github-release-notification-api/internal/usecase/confirm"
	"github.com/umunevich/github-release-notification-api/internal/usecase/scanner"
	"github.com/umunevich/github-release-notification-api/internal/usecase/subscribe"
	"github.com/umunevich/github-release-notification-api/internal/usecase/subscriptions"
	"github.com/umunevich/github-release-notification-api/internal/usecase/unsubscribe"
	"github.com/umunevich/github-release-notification-api/pkg/httpserver"
	"github.com/umunevich/github-release-notification-api/pkg/logger"
	"github.com/umunevich/github-release-notification-api/pkg/mailer"
	"github.com/umunevich/github-release-notification-api/pkg/postgres"
	"github.com/umunevich/github-release-notification-api/pkg/postgres/migration"
)

type useCases struct {
	subscribe        *subscribe.Subscribe
	confirm          *confirm.Confirm
	unsubscribe      *unsubscribe.Unsubscribe
	getSubscriptions *subscriptions.GetSubscriptions
	scanner          *scanner.Scanner
}

type servers struct {
	http *httpserver.Server
}

func Run(cfg *config.Config) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	l, err := logger.New(cfg.Log.Level)
	if err != nil {
		log.Fatalf("logger creating error: %s", err.Error())
	}
	defer l.Sync()

	pg, err := postgres.New(ctx, postgres.Config{
		URL:          cfg.Postgres.URL,
		MaxPoolSize:  cfg.Postgres.PoolMax,
		ConnAttempts: 5,
		ConnTimeout:  2 * time.Second,
	})
	if err != nil {
		l.Fatal("db connection error", logger.Err(err))
	}
	defer pg.Close()

	applyMigrations(l, pg)

	useCases := initUseCases(pg, *l, cfg)

	servrs := initServers(cfg, *l, useCases)

	servrs.startServers()

	go useCases.scanner.Start(ctx)

	servrs.waitForShutDown(*l)
}

func applyMigrations(l *logger.ZapLogger, pg *postgres.Postgres) {
	if err := migration.Run(pg.Pool, migration.Config{Dir: "/migrations"}); err != nil {
		l.Fatal("migration error", logger.Err(err))
	}

	l.Info("migrations applied")
}

func initUseCases(pg *postgres.Postgres, l logger.ZapLogger, cfg *config.Config) useCases {
	repositoryRepo := persistent.NewRepository(pg)
	subscriptionRepo := persistent.NewSubscriptionRepo(pg)
	githubRepo := webapi.NewGitHubRepo(cfg.GitHubApi.Token)
	repoParser := entity.NewRepositryParser()
	mailer := mailer.NewSMTP(
		cfg.SMTP.Host,
		cfg.SMTP.Port,
		cfg.SMTP.Username,
		cfg.SMTP.Password,
		cfg.SMTP.From,
		cfg.App.BaseURL,
		l,
	)
	scanner := scanner.New(
		repositoryRepo,
		subscriptionRepo,
		githubRepo,
		mailer,
		l,
		1*time.Minute,
	)

	return useCases{
		subscribe:        subscribe.NewSubscribe(repositoryRepo, subscriptionRepo, githubRepo, repoParser, mailer),
		confirm:          confirm.New(subscriptionRepo, repoParser, mailer),
		unsubscribe:      unsubscribe.New(subscriptionRepo),
		getSubscriptions: subscriptions.New(subscriptionRepo),
		scanner:          scanner,
	}
}

func initServers(cfg *config.Config, l logger.ZapLogger, uc useCases) servers {
	handler := restapi.NewHandler(*uc.subscribe, *uc.confirm, *uc.unsubscribe, *uc.getSubscriptions)
	router := restapi.NewRouter(handler)

	httpServer := httpserver.New(
		l,
		httpserver.Port(cfg.HTTP.Port),
		httpserver.Timeout(60*time.Second),
	)

	httpServer.SetHandler(router)

	return servers{
		http: httpServer,
	}
}

func (s *servers) startServers() {
	s.http.Start()
}

func (s *servers) waitForShutDown(l logger.ZapLogger) {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	var err error

	select {
	case sig := <-interrupt:
		l.Info("app - Run - signal:", logger.Any("sig", sig.String()))
	case err = <-s.http.Notify():
		l.Error("app - Run - httpServer.Notify:", logger.Err(err))
	}

	s.shutdownServers(l)
}

func (s *servers) shutdownServers(l logger.ZapLogger) {
	if err := s.http.Shutdown(); err != nil {
		l.Error("app - Run - httpServer.Shutdown:", logger.Err(err))
	}
}
