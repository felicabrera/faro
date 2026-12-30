package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/mod/sumdb/note"
)

func TestRunCheckpoint(t *testing.T) {
	const origin = "faro.example/test"
	privateKey, publicKey, err := note.GenerateKey(nil, origin)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := note.NewSigner(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	root := sha256.Sum256(nil)
	encodedRoot := base64.StdEncoding.EncodeToString(root[:])
	signed, err := note.Sign(&note.Note{Text: origin + "\n0\n" + encodedRoot + "\n"}, signer)
	if err != nil {
		t.Fatal(err)
	}
	const successPrefix = "OK origin=" + origin + " size=0 root="
	for _, tc := range []struct {
		name    string
		base    string
		path    string
		status  int
		body    string
		wantErr string
	}{
		{"direct log", "", "/checkpoint", http.StatusOK, string(signed), ""},
		{"edge API prefix", "/api/", "/api/checkpoint", http.StatusOK, string(signed), ""},
		{"HTTP error", "", "/checkpoint", http.StatusNotFound, string(signed), "HTTP 404"},
		{"invalid note", "", "/checkpoint", http.StatusOK, "unsigned", "failed to verify signatures"},
		{"large response", "", "/checkpoint", http.StatusOK, strings.Repeat("x", maxCheckpointBytes+1), "exceeds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != tc.path {
					t.Errorf("got %s %s, want GET %s", r.Method, r.URL.Path, tc.path)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)

			var stdout bytes.Buffer
			err := runCheckpoint([]string{"--log-url", server.URL + tc.base, "--key", publicKey}, &stdout)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) || stdout.Len() != 0 {
					t.Fatalf("got output %q and error %v, want empty output and error containing %q", stdout.String(), err, tc.wantErr)
				}
				return
			}
			if want := successPrefix + encodedRoot + "\n"; err != nil || stdout.String() != want {
				t.Fatalf("got output %q and error %v, want %q and nil error", stdout.String(), err, want)
			}
		})
	}
}
