package main

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestFaceSignNeverStartsWithLicensingDisabled(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	guard, commandOnly, err := prepareOfflineAuth(config{OfflineAuth: false}, logger)
	if err == nil || guard != nil || commandOnly {
		t.Fatalf("disabled licensing unexpectedly allowed: guard=%v command=%v err=%v", guard, commandOnly, err)
	}
}

func TestUntrustedLicensingKeyOverrideFailsClosed(t *testing.T) {
	t.Setenv("FACESIGN_OFFLINE_PUBLIC_KEYS", "attacker-key")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	guard, commandOnly, err := prepareOfflineAuth(config{OfflineAuth: true}, logger)
	if err == nil || guard != nil || commandOnly {
		t.Fatalf("untrusted signing key was accepted: guard=%v command=%v err=%v", guard, commandOnly, err)
	}
	if os.Getenv("FACESIGN_OFFLINE_PUBLIC_KEYS") == "" {
		t.Fatal("test key environment was unexpectedly empty")
	}
}

func TestActivationPageOnlyAcceptsSignedOfflineFile(t *testing.T) {
	if !strings.Contains(offlineLicensePage, "action=\"{{BASE_PATH}}/import\"") ||
		!strings.Contains(offlineLicensePage, "name=\"license\"") ||
		!strings.Contains(offlineLicensePage, "{{BASE_PATH}}/device-request") {
		t.Fatal("missing signed offline license import and device request UI")
	}
}
