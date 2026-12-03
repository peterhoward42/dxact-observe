package app

import (
	"os"
	"strings"
)

// DefaultIngestOrigins lists DrawExact production and local Vite development
// origins allowed to POST events cross-origin.
var DefaultIngestOrigins = []string{
	"https://drawexact.click",
	"https://www.drawexact.click",
	"https://app.drawexact.click",
	"http://localhost:5173",
	"http://127.0.0.1:5173",
}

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

// Allows reports whether the Origin header value may ingest. An empty origin
// means the request did not identify a browser origin (for example curl).
func (p *IngestOriginPolicy) Allows(origin string) bool {
	if origin == "" {
		return true
	}
	_, ok := p.allowed[origin]
	return ok
}