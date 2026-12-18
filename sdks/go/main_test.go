package b4n1secrets

import (
	"os"
	"regexp"
	"testing"
)

// engineGuard skips when no engine can be resolved: the package no longer ships
// binaries, so the engine comes from B4N1_SECRETS_BIN or from the release asset (verified by
// SHA-256 and cached). A skip here is loud, never a silent pass.
func engineGuard(t *testing.T) {
	t.Helper()
	if os.Getenv("B4N1_SECRETS_BIN") != "" {
		return
	}
	if _, err := resolveEngine(); err != nil {
		t.Skipf("no engine available (set B4N1_SECRETS_BIN): %v", err)
	}
}

// El motor empaquetado responde con su franja de versión.
func TestVersion(t *testing.T) {
	engineGuard(t)
	client := NewClient()
	version, err := client.Version()
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if !regexp.MustCompile(`secrets v?\d+\.\d+\.\d+`).MatchString(version) {
		t.Fatalf("version inesperada: %q", version)
	}
}
