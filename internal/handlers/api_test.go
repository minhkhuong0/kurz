package handlers

import (
    "testing"
	"context"
	"time"
    // "net/http/httptest"
	"forge.nhmk.de/khuong/kurz/internal/db/mock"
	"forge.nhmk.de/khuong/kurz/internal/db"
	// "context"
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

func TestRetrieveCodeError(t *testing.T) {
	repo := mock.NewRepository()
	h := Handler{ Repo: repo, DefaultLength: 3, InsertAttempts: 3 }
	_, err := h.retrieveCode("test")
	if err == nil {
		t.Errorf("Retrieved non existent code")
	}
}

func TestRetrieveCode(t *testing.T) {
	repo := mock.NewRepository()
	h := Handler{ Repo: repo, DefaultLength: 3, InsertAttempts: 3 }
	url := db.Shorturl{
		Code: "abc", Url: "https://example.com",
		CreatedAt: time.Now(), ExpiresAt: time.Now(),
	}
	repo.CreateUrl(context.Background(), url)
	urlRes, err := h.retrieveCode("abc")
	if err != nil || url != urlRes {
		t.Errorf("Url not retrieved")
	}
}
