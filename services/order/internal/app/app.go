package app

import (
	"awesomeProject/pkg/config"
	"awesomeProject/pkg/logger"
	"awesomeProject/pkg/migrator"
	"awesomeProject/pkg/postgres"
	"awesomeProject/services/order/internal/app/migrations"
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
)

type App struct {
	pool       *pgxpool.Pool
	grpcServer *grpc.Server   //TODO:написать gRPC сервер
	closer     *closer.Closer //TODO:написать graceful shutdown
}

func New(ctx context.Context) (*App, error) {
	if err := config.LoadDotEnv(".env"); err != nil {
		return nil, fmt.Errorf("app.New: %w", err)
	}

	env := config.Get("APP_ENV", "local")
	grpcAddr := config.MustGet("GRPC_ADDR")
	dsn := config.MustGet("DATABASE_URL")

	logger.Setup(env)

	log := logger.With("service", "order")
	log.Info("starting app order", "env", env, "grpc_addr", grpcAddr)

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("app.New: %w", err)
	}
	defer pool.Close()

	sqlDb := stdlib.OpenDBFromPool(pool)
	defer sqlDb.Close()

	m, err := migrator.EmbedMigrations(sqlDb, migrations.FS, ".")
	if err != nil {
		return nil, fmt.Errorf("app.New: %w", err)
	}
	if err := m.Up(); err != nil {
		return nil, fmt.Errorf("app.New: %w", err)
	}

	return &App{
		pool: pool,
	}, nil
}

func (a *App) Run() error {
	grpcAddr := config.MustGet("GRPC_ADDR")
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("app.Run: %w", err)
	}

	errCh := make(chan error, 1)
	go func() {
		if err := a.grpcServer.Serve(lis); err != nil {
			errCh <- fmt.Errorf("app.Run: %w", err)
		}
	}()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
}
