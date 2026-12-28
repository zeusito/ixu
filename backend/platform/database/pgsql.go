package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"backend/platform/configurer"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

const slowQueryThreshold = 3 * time.Second

type DatabaseConnection struct {
	Pool *pgxpool.Pool
	DB   *bun.DB
}

func MustCreatePooledConnection(dbConfig configurer.DatabaseConfigurations) *DatabaseConnection {
	if !dbConfig.Enabled {
		slog.Warn("database is disabled")
		return &DatabaseConnection{}
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", dbConfig.Username, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.DbName)

	parsedCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		slog.Error("failed to parse database configuration", slog.String("error", err.Error()))
		panic("failed to parse database configuration")
	}

	// Pool settings, min and max connections will be the same, effectively creating a fixed size pool
	parsedCfg.MaxConns = int32(dbConfig.PoolSize) //nolint:gosec // fixed size pool
	parsedCfg.MinConns = int32(dbConfig.PoolSize) //nolint:gosec // fixed size pool
	parsedCfg.MaxConnLifetime = 3 * time.Minute
	parsedCfg.ConnConfig.Tracer = &queryTracer{}

	// Init a connection pool
	pool, err := pgxpool.NewWithConfig(context.Background(), parsedCfg)
	if err != nil {
		slog.Error("Error creating database connection pool", slog.String("error", err.Error()))
		return nil
	}

	// Verify the connection by pinging the database
	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("Error pinging database", slog.String("error", err.Error()))
		pool.Close()
		return nil
	}

	// Wrap the existing pgx pool so Bun reuses its settings and tracer.
	// Closing the sql.DB does not close the underlying pool.
	sqlDB := stdlib.OpenDBFromPool(pool)
	db := bun.NewDB(sqlDB, pgdialect.New())

	slog.Info("Successfully connected to database")

	return &DatabaseConnection{Pool: pool, DB: db}
}

func (c *DatabaseConnection) Close() {
	if c.DB != nil {
		if err := c.DB.Close(); err != nil {
			slog.Warn("failed to close database", slog.String("error", err.Error()))
		}
	}
	if c.Pool != nil {
		c.Pool.Close()
	}
}

type queryTraceKey struct{}

type queryTrace struct {
	sql   string
	start time.Time
}

// queryTracer implements pgx.QueryTracer to log slow and failed queries.
type queryTracer struct{}

func (t *queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, queryTraceKey{}, queryTrace{sql: data.SQL, start: time.Now()})
}

func (t *queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	trace, ok := ctx.Value(queryTraceKey{}).(queryTrace)
	if !ok {
		return
	}

	elapsed := time.Since(trace.start)
	args := []any{
		slog.String("sql", trace.sql),
		slog.Duration("elapsed", elapsed),
	}

	switch {
	case data.Err != nil:
		slog.Error("query failed", append(args, slog.String("error", data.Err.Error()))...)
	case elapsed > slowQueryThreshold:
		slog.Warn("slow query", args...)
	default:
		slog.Debug("query executed", args...)
	}
}
