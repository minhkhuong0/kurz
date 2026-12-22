package handlers

import (
	"context"
	"fmt"
	"forge.nhmk.de/khuong/kurz/internal/db"
	"maps"
	"slices"
)

type MockRepo struct {
	urls map[string]db.Shorturl
}

func (repo *MockRepo) Close() {
}

func (repo *MockRepo) GetUrl(_ context.Context, code string) (db.Shorturl, error) {
	if repo.urls[code] == (db.Shorturl{}) {
		return db.Shorturl{}, fmt.Errorf("Key %s not in map", code)
	}
	return repo.urls[code], nil
}

func (repo *MockRepo) DeleteUrl(_ context.Context, code string) error {
	if repo.urls[code] == (db.Shorturl{}) {
		return fmt.Errorf("Key %s not in map", code)
	}
	repo.urls[code] = db.Shorturl{}
	return nil
}

func (repo *MockRepo) CreateUrl(_ context.Context, arg db.Shorturl) error {
	if repo.urls[arg.Code] == (db.Shorturl{}) {
		repo.urls[arg.Code] = arg
		return nil
	}
	return fmt.Errorf("Key %s already in map", arg.Code)
}

func (repo *MockRepo) ListUrls(_ context.Context) ([]db.Shorturl, error) {
	return slices.Collect(maps.Values(repo.urls)), nil
}

func NewRepository() db.UrlRepository {
	return &MockRepo{
		urls: make(map[string]db.Shorturl),
	}
}
