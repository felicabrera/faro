// Package verify authenticates and parses checkpoints published by FARO.
package verify

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/transparency-dev/formats/log"
	"golang.org/x/mod/sumdb/note"
)

// Checkpoint verifies the log signature and parses a FARO checkpoint. The
// verifier key must come from trusted configuration. When origin is empty,
// the key's name is the expected origin, matching how FARO signs checkpoints.
func Checkpoint(raw []byte, verifierKey, origin string) (*log.Checkpoint, error) {
	verifier, err := note.NewVerifier(verifierKey)
	if err != nil {
		return nil, fmt.Errorf("verify: invalid verifier key: %w", err)
	}
	if origin == "" {
		origin = verifier.Name()
	}
	checkpoint, _, signed, err := log.ParseCheckpoint(raw, origin, verifier)
	if err != nil {
		return nil, fmt.Errorf("verify: %w", err)
	}
	if len(checkpoint.Hash) != sha256.Size {
		return nil, fmt.Errorf("verify: root hash has %d bytes, want %d", len(checkpoint.Hash), sha256.Size)
	}
	// Re-encoding checks canonical decimal and base64. C2SP allows trailing
	// extension lines, provided none of them are empty.
	if !strings.HasPrefix(signed.Text, string(checkpoint.Marshal())) || strings.Contains(signed.Text, "\n\n") {
		return nil, fmt.Errorf("verify: checkpoint text is not canonical")
	}
	return checkpoint, nil
}
