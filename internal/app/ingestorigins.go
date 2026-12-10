package app

import (
	"os"
	"strings"
)

// ProductionIngestOrigins lists DrawExact browser origins that may POST events
// to the deployed Observe service. Production must set OBSERVE_INGEST_ORIGINS
// to this list (or a subset); it must not rely on localhost entries.
var ProductionIngestOrigins = []string{
	"https://drawexact.click",
	"https://www.drawexact.click",
	"https://app.drawexact.click",
}

// localDevIngestOrigins are Vite dev-server origins allowed when running Observe
// locally with the default policy (OBSERVE_INGEST_ORIGINS unset).
var localDevIngestOrigins = []string{
	"http://localhost:5173",
	"http://127.0.0.1:5173",
}

// DefaultIngestOrigins is used when OBSERVE_INGEST_ORIGINS is unset: production
// DrawExact origins plus local Vite development hosts.
var DefaultIngestOrigins = append(
	append([]string{}, ProductionIngestOrigins...),
	localDevIngestOrigins...,
)

const ingestOriginsEnv = "OBSERVE_INGEST_ORIGINS"

// IngestOriginPolicy decides whether a request Origin may ingest cross-origin.
type IngestOriginPolicy struct {
	allowed map[string]struct{}
}

// NewIngestOriginPolicy returns a policy for the supplied origin list. An
// empty list uses DefaultIngestOrigins.
func NewIngestOriginPolicy(origins []string) *IngestOriginPolicy {
	if len(origins) == 0 {
		origins = DefaultIngestOrigins
	}
	allowed := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}
		allowed[origin] = struct{}{}
	}
	return &IngestOriginPolicy{allowed: allowed}
}

// IngestOriginPolicyFromEnv reads OBSERVE_INGEST_ORIGINS as a comma-separated
// list. When unset, DefaultIngestOrigins is used.
func IngestOriginPolicyFromEnv() *IngestOriginPolicy {
	raw := strings.TrimSpace(os.Getenv(ingestOriginsEnv))
	if raw == "" {
		return NewIngestOriginPolicy(nil)
	}
	parts := strings.Split(raw, ",")
	return NewIngestOriginPolicy(parts)
}

// Allows reports whether the Origin header value may ingest. Missing or empty
// Origin is rejected so non-browser clients cannot bypass the allow list.
func (p *IngestOriginPolicy) Allows(origin string) bool {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return false
	}
	_, ok := p.allowed[origin]
	return ok
}