package main

import (
	"io"
	"log/slog"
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

func TestActivationPageOnlyAcceptsSignedOfflineFile(t *testing.T) {
	if !strings.Contains(offlineLicensePage, "action=\"/import\"") ||
		!strings.Contains(offlineLicensePage, "name=\"license\"") ||
		!strings.Contains(offlineLicensePage, "/device-request") {
		t.Fatal("missing signed offline license import and device request UI")
	}
}
