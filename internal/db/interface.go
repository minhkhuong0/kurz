package db

import (
	"context"
	"time"
)

type UrlRepository interface {
	GetUrl(ctx context.Context, code string) (Shorturl, error)
	CreateUrl(ctx context.Context, params CreateUrlParams) error
	ListUrls(ctx context.Context) ([]Shorturl, error)
	DeleteUrl(ctx context.Context, code string) error
	Close()
}

type CreateUrlParams struct {
	Code      string    `json:"code"`
	Url       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Shorturl struct {
	Code      string    `json:"code"`
	Url       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}
