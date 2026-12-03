package app_test

import (
	"testing"

	"github.com/peterhoward42/dxact-observe/internal/app"
)

func TestIngestOriginPolicyAllowsEmptyOrigin(t *testing.T) {
	t.Parallel()

	policy := app.NewIngestOriginPolicy([]string{"https://drawexact.click"})
	if !policy.Allows("") {
		t.Fatal("empty origin should be allowed for non-browser clients")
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