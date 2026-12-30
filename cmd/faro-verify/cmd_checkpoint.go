package main

import (
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/felicabrera/faro/internal/verify"
)

// Bound the amount of untrusted checkpoint data buffered before verification.
const maxCheckpointBytes = 1 << 20

func runCheckpoint(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("checkpoint", flag.ContinueOnError)
	logURL := fs.String("log-url", "", "base URL of the log API (required)")
	verifierKey := fs.String("key", "", "trusted public verifier key (required)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *logURL == "" || *verifierKey == "" {
		return fmt.Errorf("checkpoint: --log-url and --key are required")
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("checkpoint: unexpected positional arguments")
	}
	baseURL, err := url.Parse(*logURL)
	if err != nil || (baseURL.Scheme != "http" && baseURL.Scheme != "https") || baseURL.Hostname() == "" {
		return fmt.Errorf("checkpoint: --log-url must be an absolute HTTP or HTTPS URL")
	}

	raw, err := fetchCheckpoint(baseURL.JoinPath("checkpoint"))
	if err != nil {
		return err
	}
	checkpoint, err := verify.Checkpoint(raw, *verifierKey, "")
	if err != nil {
		return fmt.Errorf("checkpoint: %w", err)
	}
	root := base64.StdEncoding.EncodeToString(checkpoint.Hash)
	if _, err := fmt.Fprintf(stdout, "OK origin=%s size=%d root=%s\n", checkpoint.Origin, checkpoint.Size, root); err != nil {
		return fmt.Errorf("checkpoint: writing result: %w", err)
	}
	return nil
}

func fetchCheckpoint(endpoint *url.URL) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("checkpoint: creating request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("checkpoint: downloading note: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("checkpoint: log returned HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxCheckpointBytes+1))
	if err != nil {
		return nil, fmt.Errorf("checkpoint: reading note: %w", err)
	}
	if len(raw) > maxCheckpointBytes {
		return nil, fmt.Errorf("checkpoint: response exceeds %d bytes", maxCheckpointBytes)
	}
	return raw, nil
}
