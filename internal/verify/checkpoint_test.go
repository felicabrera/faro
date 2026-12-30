package verify_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/mod/sumdb/note"

	"github.com/felicabrera/faro/internal/verify"
)

func TestCheckpoint(t *testing.T) {
	const origin = "faro.example/test"
	signer, key := newCheckpointSigner(t, origin)
	root := sha256.Sum256([]byte("test tree"))
	encodedRoot := base64.StdEncoding.EncodeToString(root[:])
	body := fmt.Sprintf("%s\n12\n%s\n", origin, encodedRoot)
	signed := signCheckpoint(t, signer, body)
	_, otherKey := newCheckpointSigner(t, "another.example/test")
	_, rotatedKey := newCheckpointSigner(t, origin)

	for _, tc := range []struct {
		name   string
		raw    []byte
		key    string
		origin string
	}{
		{"explicit origin", signed, key, origin},
		{"origin from key", signed, key, ""},
		{"extension", signCheckpoint(t, signer, body+"extension\n"), key, origin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := verify.Checkpoint(tc.raw, tc.key, tc.origin)
			if err != nil {
				t.Fatal(err)
			}
			if got.Origin != origin || got.Size != 12 || !bytes.Equal(got.Hash, root[:]) {
				t.Fatalf("got %+v, want origin %q, size 12 and root %x", got, origin, root)
			}
		})
	}

	for _, tc := range []struct {
		name   string
		raw    []byte
		key    string
		origin string
	}{
		{"invalid signature", bytes.Replace(signed, []byte("\n12\n"), []byte("\n13\n"), 1), key, origin},
		{"key from another log", signed, otherKey, origin},
		{"different key for same log", signed, rotatedKey, origin},
		{"wrong origin", signed, key, "another.example/test"},
		{"wrong origin with key default", signCheckpoint(t, signer, "another.example/test\n12\n"+encodedRoot+"\n"), key, ""},
		{"malformed key", signed, "not a verifier key", origin},
		{"unsigned checkpoint", []byte(body), key, origin},
		{"missing root", signCheckpoint(t, signer, origin+"\n12\n"), key, origin},
		{"noncanonical size", signCheckpoint(t, signer, origin+"\n012\n"+encodedRoot+"\n"), key, origin},
		{"size overflow", signCheckpoint(t, signer, origin+"\n18446744073709551616\n"+encodedRoot+"\n"), key, origin},
		{"short root", signCheckpoint(t, signer, origin+"\n12\nYQ==\n"), key, origin},
		{"noncanonical root", signCheckpoint(t, signer, origin+"\n12\n"+strings.Repeat("A", 42)+"B=\n"), key, origin},
		{"blank extension line", signCheckpoint(t, signer, body+"\nextension\n"), key, origin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := verify.Checkpoint(tc.raw, tc.key, tc.origin); err == nil || got != nil {
				t.Fatalf("got (%+v, %v), want (nil, error)", got, err)
			}
		})
	}
}

func newCheckpointSigner(t *testing.T, name string) (note.Signer, string) {
	t.Helper()
	privateKey, publicKey, err := note.GenerateKey(nil, name)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := note.NewSigner(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	return signer, publicKey
}

func signCheckpoint(t *testing.T, signer note.Signer, text string) []byte {
	t.Helper()
	signed, err := note.Sign(&note.Note{Text: text}, signer)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}
