// Package phase1 loads the frozen Phase 1 fixture event corpus.
package phase1

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/peterhoward42/dxact-observe/internal/event"
)

// ReferenceToday is the UTC calendar date used when deriving expected answers
// for the first three queries in tests.
const ReferenceToday = "2026-12-03"

// Events returns every fixture envelope parsed through the ingest validator.
func Events() ([]event.Envelope, error) {
	raw, err := readCorpusBytes()
	if err != nil {
		return nil, err
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("decode fixture array: %w", err)
	}
	out := make([]event.Envelope, 0, len(items))
	for i, item := range items {
		env, err := event.Parse(item)
		if err != nil {
			return nil, fmt.Errorf("fixture event %d: %w", i, err)
		}
		out = append(out, env)
	}
	return out, nil
}

func readCorpusBytes() ([]byte, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("resolve corpus path")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	path := filepath.Join(repoRoot, "testdata", "phase1-fixtures", "events.json")
	return os.ReadFile(path)
}