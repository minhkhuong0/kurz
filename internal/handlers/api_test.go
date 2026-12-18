package handlers

import (
    "testing"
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

func setupHandler(t *testing.T) (*Handler, db.Shorturl) {
	t.Helper()
	
	repo := mock.NewRepository()
	h := &Handler{ Repo: repo, DefaultLength: 3, InsertAttempts: 3 }
	url := db.Shorturl{
		Code: "abc", Url: "https://example.com",
		CreatedAt: time.Now(), ExpiresAt: time.Now(),
	}
	repo.CreateUrl(context.Background(), url)
	return h, url
}

func TestRetrieveCodeError(t *testing.T) {
	h, _ := setupHandler(t)

	_, err := h.retrieveCode("test")
	if err == nil {
		t.Errorf("Retrieved non existent code %v:", err)
	}
}

func TestRetrieveCode(t *testing.T) {
	h, url := setupHandler(t)

	urlRes, err := h.retrieveCode("abc")
	if err != nil || url != urlRes {
		t.Errorf("Url not retrieved")
	}
}

func TestRedirect(t *testing.T) {
	h, url := setupHandler(t)
	r, err := SetupRouter(h)
	if err != nil {
		t.Error(err)
	}

	tests := []struct {
		code string
		status int
		url string
	}{
		{ url.Code, 301, url.Url },
		{ "test", 404, "" },
	}
	
	for _, tt := range tests {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/" + tt.code, nil)
		r.ServeHTTP(w, req)

		if w.Code != tt.status {
			t.Errorf("Got status %d, expected %d", w.Code, tt.status)
		}
		if w.Code == 301 {
			location, _ := w.Result().Location()
			locationStr := location.String()
			if locationStr != tt.url {
				t.Errorf("Got location %s, expected %s", locationStr, tt.url)
			}
		}
	}
}
