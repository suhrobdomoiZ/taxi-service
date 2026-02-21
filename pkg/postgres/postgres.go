package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMaxConns         = 10               //максимальное число подключений в пуле
	defaultMaxConnfLifeTime = time.Hour        //длительность соединения
	defaultMaxConnIdleTime  = 30 * time.Minute //время бездействия соединения
	defaultConnectTimeout   = 5 * time.Second  //таймаут на установку соединения
)

type Options struct {
	MaxConns        int32
	MaxConnLifeTime time.Duration
	MaxConnIdleTime time.Duration
	ConnectTimeout  time.Duration
}

// postgres://user:password@localhost:5432/dbName?sslMode=disable --> это вот так выглядит dsn
func NewPool(ctx context.Context, dsn string, opts ...Options) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres.NewPool: %w", err)
	}
	opt := defaultOptions()
	if len(opts) > 0 {
		applyOptions(cfg, opts[0])
	} else {
		applyOptions(cfg, *opt)
	}

	connectCtx, cancel := context.WithTimeout(ctx, opt.ConnectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("postgres.NewPool: %w", err)
	}

	if err := pool.Ping(connectCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres.NewPool: %w", err)
	}

	return pool, nil

}
func defaultOptions() *Options { //дефолтные опции
	return &Options{
		MaxConns:        defaultMaxConns,
		MaxConnLifeTime: defaultMaxConnfLifeTime,
		MaxConnIdleTime: defaultMaxConnIdleTime,
		ConnectTimeout:  defaultConnectTimeout,
	}

}
func MustNewPool(ctx context.Context, dsn string, opts ...Options) *pgxpool.Pool { //должен быть создан пул соединений
	pool, err := NewPool(ctx, dsn, opts...)
	if err != nil {
		panic(err)
	}

	return pool

}
func applyOptions(cfg *pgxpool.Config, opts Options) { //устанавливаем опции
	if opts.MaxConns > 0 {
		cfg.MaxConns = opts.MaxConns
	}
	if opts.MaxConnLifeTime > 0 {
		cfg.MaxConnLifetime = opts.MaxConnLifeTime
	}
	if opts.MaxConnIdleTime > 0 {
		cfg.MaxConnIdleTime = opts.MaxConnIdleTime
	}
	if opts.ConnectTimeout > 0 {
		cfg.PingTimeout = opts.ConnectTimeout
	}
}
