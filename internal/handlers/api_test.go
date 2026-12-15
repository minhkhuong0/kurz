package handlers

import (
    "testing"
    // "net/http/httptest"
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
