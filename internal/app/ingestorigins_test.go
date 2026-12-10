package app_test

import (
	"testing"

	"github.com/peterhoward42/dxact-observe/internal/app"
)

func TestIngestOriginPolicyRejectsEmptyOrigin(t *testing.T) {
	t.Parallel()

	policy := app.NewIngestOriginPolicy([]string{"https://drawexact.click"})
	if policy.Allows("") {
		t.Fatal("missing Origin must not bypass the allow list")
	}
}

func TestIngestOriginPolicyAllowsConfiguredOrigin(t *testing.T) {
	t.Parallel()

	policy := app.NewIngestOriginPolicy([]string{"https://drawexact.click"})
	if !policy.Allows("https://drawexact.click") {
		t.Fatal("configured origin should be allowed")
	}
}

func TestIngestOriginPolicyRejectsUnknownOrigin(t *testing.T) {
	t.Parallel()

	policy := app.NewIngestOriginPolicy([]string{"https://drawexact.click"})
	if policy.Allows("https://evil.example") {
		t.Fatal("unknown origin should be rejected")
	}
}