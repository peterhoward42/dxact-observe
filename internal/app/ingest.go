package app

import (
	"io"
	"mime"
	"net/http"

	"github.com/peterhoward42/dxact-observe/internal/event"
)

// maxIngestBodyBytes limits POST / payload size before JSON parsing.
const maxIngestBodyBytes = 16 * 1024

// handlePost receives one telemetry envelope at POST /.
func (a *Application) handlePost(w http.ResponseWriter, r *http.Request) {
	if cleanURLPath(r.URL.Path) != "/" {
		a.methodNotAllowed(w, r)
		return
	}

	origin := r.Header.Get("Origin")
	if origin != "" && !a.deps.IngestOrigins.Allows(origin) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if origin != "" {
		setIngestCORSHeaders(w, origin)
	}

	if !isJSONContentType(r.Header.Get("Content-Type")) {
		w.WriteHeader(http.StatusUnsupportedMediaType)
		return
	}

	limited := io.LimitReader(r.Body, maxIngestBodyBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if len(body) > maxIngestBodyBytes {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}

	envelope, err := event.Parse(body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := event.ValidateIngest(envelope); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := a.deps.Store.Save(r.Context(), envelope); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// isJSONContentType reports whether header is application/json, optionally
// with parameters such as charset=utf-8.
func isJSONContentType(header string) bool {
	mediaType, _, err := mime.ParseMediaType(header)
	if err != nil {
		return false
	}
	return mediaType == "application/json"
}