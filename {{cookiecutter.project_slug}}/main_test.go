package main

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"{{ cookiecutter.project_slug }}/internal/config"
)

func TestHealth(t *testing.T) {
	app := NewApp(config.Config{APIToken: "t", Port: "8080"})
	resp, err := app.Test(httptest.NewRequest("GET", "/health", nil))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v status=%d", err, resp.StatusCode)
	}
}

func TestPredictAuth(t *testing.T) {
	app := NewApp(config.Config{APIToken: "t", Port: "8080"})

	noAuth := httptest.NewRequest("POST", "/predict", bytes.NewBufferString(`{"features":[1,2,3]}`))
	noAuth.Header.Set("Content-Type", "application/json")
	r1, _ := app.Test(noAuth)
	if r1.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", r1.StatusCode)
	}

	ok := httptest.NewRequest("POST", "/predict", bytes.NewBufferString(`{"features":[1,2,3]}`))
	ok.Header.Set("Content-Type", "application/json")
	ok.Header.Set("Authorization", "Bearer t")
	r2, _ := app.Test(ok)
	if r2.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", r2.StatusCode)
	}
}
