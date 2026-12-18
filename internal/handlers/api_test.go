package handlers

import (
    "testing"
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
	urls := []db.Shorturl {
		{
			Code: "aaa", Url: "https://nhmk.de",
			CreatedAt: time.Now(), ExpiresAt: time.Now(),
		},
		{
			Code: "abc", Url: "https://example.com",
			CreatedAt: time.Now(), ExpiresAt: time.Now(),
		},
	}
	repo.CreateUrl(context.Background(), urls[0])
	repo.CreateUrl(context.Background(), urls[1])
	return h, urls
}

func TestRetrieveCodeError(t *testing.T) {
	h, _ := setupHandler(t)

	_, err := h.retrieveCode("test")
	if err == nil {
		t.Errorf("Retrieved non existent code %v:", err)
	}
}

func TestRetrieveCode(t *testing.T) {
	h, urls := setupHandler(t)

	urlRes, err := h.retrieveCode("abc")
	if err != nil || urls[0] != urlRes {
		t.Errorf("Url not retrieved")
	}
	for url in urls {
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

	wantJson, _ := json.Marshal(urls)
	if w.Code != http.StatusOK {
		t.Errorf("Got status %d, expected %d", w.Code, http.StatusOK)
	} else if w.Body.String() != string(wantJson){
		t.Errorf("Got body %s, expected %s", w.Body.String(), string(wantJson))
	}
}
