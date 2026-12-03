package app

import (
	"net/http"
)

const (
	ingestCORSAllowMethods = "POST, OPTIONS"
	ingestCORSAllowHeaders = "Content-Type"
)

func setIngestCORSHeaders(w http.ResponseWriter, origin string) {
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Add("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Methods", ingestCORSAllowMethods)
	w.Header().Set("Access-Control-Allow-Headers", ingestCORSAllowHeaders)
}

func (a *Application) handleIngestOptions(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" || !a.deps.IngestOrigins.Allows(origin) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	setIngestCORSHeaders(w, origin)
	w.WriteHeader(http.StatusNoContent)
}