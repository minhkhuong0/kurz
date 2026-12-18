package handlers

import (
    "testing"
	"sort"
	"encoding/json"
	"context"
	"time"
	"net/http"
    "net/http/httptest"

	"forge.nhmk.de/khuong/kurz/internal/db/mock"
	"forge.nhmk.de/khuong/kurz/internal/db"
)

func TestValidateValidUrl(t *testing.T) {
	url := "https://example.com/abc"
	if !validateUrl(url) {
		t.Errorf("Valid url doesn't pass")
	}
}

func TestValidateInvalidUrl(t *testing.T) {
	url := "hello/abc"
	if validateUrl(url) {
		t.Errorf("Invalid url passes")
	}
}

func TestPostUrl(t *testing.T) {
	
}

func setupHandler(t *testing.T) (*Handler, []db.Shorturl) {
	t.Helper()
	
	repo := mock.NewRepository()
	h := &Handler{ Repo: repo, DefaultLength: 3, InsertAttempts: 3 }
	now := time.Now().Round(time.Second)
	urls := []db.Shorturl {
		{
			Code: "aaa", Url: "https://nhmk.de",
			CreatedAt: now, ExpiresAt: now,
		},
		{
			Code: "abc", Url: "https://example.com",
			CreatedAt: now, ExpiresAt: now,
		},
	}
	repo.CreateUrl(context.Background(), urls[0])
	repo.CreateUrl(context.Background(), urls[1])
	for _, url := range urls {
		repo.CreateUrl(context.Background(), url)
	}
	return h, urls
}

func TestRetrieveCode(t *testing.T) {
	h, urls := setupHandler(t)

	type test struct {
		code string
		want bool
		wantUrl string
	}
	tests := make([]test, 0, len(urls))
	for _, url := range urls {
		tests = append(tests, test{ url.Code, true, url.Url })
	}
	tests = append(tests, test{ "fail", false, "" })
	
	for i, tt := range tests {
		urlRes, err := h.retrieveCode(tt.code)
		if !tt.want {
			if err == nil {
				t.Errorf("Expected to fail")
			}
		} else if urlRes != urls[i] {
			t.Errorf("Expected %s, got %s", urlRes, urls[i])
		}
	}
}

func TestRedirect(t *testing.T) {
	h, urls := setupHandler(t)
	r, err := SetupRouter(h)
	if err != nil {
		t.Error(err)
	}

	tests := []struct {
		code string
		wantCode int
		wantLocation string
	}{
		{ urls[0].Code, http.StatusMovedPermanently, urls[0].Url },
		{ "test", http.StatusNotFound, "" },
	}
	
	for _, tt := range tests {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/" + tt.code, nil)
		r.ServeHTTP(w, req)

		if w.Code != tt.wantCode {
			t.Errorf("Got status %d, expected %d", w.Code, tt.wantCode)
		}
		if w.Code == http.StatusMovedPermanently {
			location, _ := w.Result().Location()
			locationStr := location.String()
			if locationStr != tt.wantLocation {
				t.Errorf("Got location %s, expected %s", locationStr, tt.wantLocation)
			}
		}
	}
}

func TestGetUrls(t *testing.T) {
	h, urls := setupHandler(t)
	r, err := SetupRouter(h)
	if err != nil {
		t.Error(err)
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/url", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Got status %d, expected %d", w.Code, http.StatusOK)
	} else {
		var urlsRes []db.Shorturl
		json.Unmarshal(w.Body.Bytes(), &urlsRes)
		sort.Slice(urlsRes, func(i, j int) bool {
			return urlsRes[i].Code < urlsRes[j].Code
		})
		sort.Slice(urls, func(i, j int) bool {
			return urls[i].Code < urls[j].Code
		})
		for i := range urlsRes {
			if urlsRes[i] != urls[i] {
				t.Errorf("Got body %s, expected %s", urlsRes, urls)
				break
			}
		}
	}
}
