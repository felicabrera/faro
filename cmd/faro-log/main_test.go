package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	"github.com/felicabrera/faro/internal/config"
	farolog "github.com/felicabrera/faro/internal/log"
	"github.com/felicabrera/faro/internal/version"
)

func TestHealthPublishesVersionAndCommitWithoutGoToolchain(t *testing.T) {
	// /health only reads the origin, so a log with nothing behind it is enough.
	lg := &farolog.Log{Origin: "faro.example/test"}
	cfg := &config.Config{StorageDir: t.TempDir()}
	srv := httptest.NewServer(routes(cfg, lg, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200", resp.StatusCode)
	}
	if strings.Contains(string(body), runtime.Version()) {
		t.Fatalf("health response %q leaks the Go version", body)
	}

	var got map[string]string
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("health response %q is not JSON: %v", body, err)
	}
	build := version.Read()
	want := map[string]string{
		"status":  "ok",
		"origin":  lg.Origin,
		"version": build.Version,
		"commit":  build.Public(),
	}
	if len(got) != len(want) {
		t.Fatalf("health response = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("health response = %v, want %v", got, want)
		}
	}
}
