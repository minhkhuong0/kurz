package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"forge.nhmk.de/khuong/kurz/internal/db"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type PostgresRepo struct {
	*Queries
	pool *pgxpool.Pool
}

func (repo *PostgresRepo) Close() {
	repo.pool.Close()
}

func toTimestamp(t time.Time) pgtype.Timestamp {
	if t.IsZero() {
		return pgtype.Timestamp{Valid: false}
	}
	return pgtype.Timestamp{Time: t, Valid: true}
}

func toTime(t pgtype.Timestamp) time.Time {
	if t.Valid {
		return t.Time
	}
	return time.Time{}
}

func toDbShorturl(pgUrl Shorturl) db.Shorturl {
	return db.Shorturl{
		Code:      pgUrl.Code,
		Url:       pgUrl.Url,
		CreatedAt: toTime(pgUrl.CreatedAt),
		ExpiresAt: toTime(pgUrl.ExpiresAt),
	}
}

func (repo *PostgresRepo) GetUrl(ctx context.Context, code string) (db.Shorturl, error) {
	pgUrl, err := repo.Queries.GetUrl(ctx, code)
	if err != nil {
		return db.Shorturl{}, err
	}
	return toDbShorturl(pgUrl), nil
}

func (repo *PostgresRepo) CreateUrl(ctx context.Context, arg db.CreateUrlParams) error {
	err := repo.Queries.CreateUrl(ctx, CreateUrlParams{
		Code:      arg.Code,
		Url:       arg.Url,
		CreatedAt: toTimestamp(arg.CreatedAt),
		ExpiresAt: toTimestamp(arg.ExpiresAt),
	})
	if err != nil {
		return err
	}
	return nil
}

func (repo *PostgresRepo) ListUrls(ctx context.Context) ([]db.Shorturl, error) {
	pgUrls, err := repo.Queries.ListUrls(ctx)
	if err != nil {
		return []db.Shorturl{}, err
	}
	urls := make([]db.Shorturl, 0, len(pgUrls))
	for _, pgUrl := range pgUrls {
		urls = append(urls, toDbShorturl(pgUrl))
	}
	return urls, nil
}

//go:embed migrations/*.sql
var fs embed.FS

func NewRepository(connUrl string) (db.UrlRepository, error) {
	pool, err := pgxpool.New(context.Background(), connUrl)
	if err != nil {
		return nil, fmt.Errorf("Can't establish a connection pool to the database %w", err)
	}

	d, err := iofs.New(fs, "migrations")
	if err != nil {
		return nil, fmt.Errorf("Migration source error: %w", err)
	}
	m, err := migrate.NewWithSourceInstance(
		"iofs", d,
		connUrl,
	)
	if err != nil {
		return nil, fmt.Errorf("Migration init error: %w", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return nil, fmt.Errorf("Migration error: %w", err)
	}

	return &PostgresRepo{
		Queries: New(pool),
		pool:    pool,
	}, nil
}
