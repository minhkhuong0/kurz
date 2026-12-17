package mock

import (
	"context"
	"fmt"
	"forge.nhmk.de/khuong/kurz/internal/db"
	"maps"
	"slices"
)

type MockRepo struct {
	Urls map[string]db.Shorturl
}

func (repo *MockRepo) Close() {
}

func (repo *MockRepo) GetUrl(_ context.Context, code string) (db.Shorturl, error) {
	if repo.Urls[code] == (db.Shorturl{}) {
		return db.Shorturl{}, fmt.Errorf("Key %s not in map", code)
	}
	return repo.Urls[code], nil
}

func (repo *MockRepo) DeleteUrl(_ context.Context, code string) error {
	if repo.Urls[code] == (db.Shorturl{}) {
		return fmt.Errorf("Key %s not in map", code)
	}
	repo.Urls[code] = db.Shorturl{}
	return nil
}

func (repo *MockRepo) CreateUrl(_ context.Context, arg db.Shorturl) error {
	if repo.Urls[arg.Code] == (db.Shorturl{}) {
		repo.Urls[arg.Code] = arg
		return nil
	}
	return fmt.Errorf("Key %s already in map", arg.Code)
}

func (repo *MockRepo) ListUrls(_ context.Context) ([]db.Shorturl, error) {
	return slices.Collect(maps.Values(repo.Urls)), nil
}

func NewRepository() db.UrlRepository {
	return &MockRepo{
		Urls: make(map[string]db.Shorturl),
	}
}
