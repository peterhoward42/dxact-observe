package event_test

import (
	"encoding/json"
	"testing"

	"github.com/peterhoward42/dxact-observe/internal/event"
)

func TestValidateIngestAcceptsApplicationOpened(t *testing.T) {
	t.Parallel()

	payload := validPayload()
	body := mustMarshal(t, payload)
	env, err := event.Parse(body)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := event.ValidateIngest(env); err != nil {
		t.Fatalf("ValidateIngest: %v", err)
	}
}

func TestValidateIngestRejectsUnknownType(t *testing.T) {
	t.Parallel()

	payload := validPayload()
	payload["type"] = "Visit ended"
	body := mustMarshal(t, payload)
	env, err := event.Parse(body)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := event.ValidateIngest(env); err == nil {
		t.Fatal("ValidateIngest: want error for unknown type")
	}
}

func TestValidateIngestRejectsApplicationOpenedParams(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		params map[string]any
	}{
		{
			name:   "missing arrival",
			params: map[string]any{"experience": "editor"},
		},
		{
			name:   "bad arrival",
			params: map[string]any{
				"arrival":    "link",
				"experience": "editor",
			},
		},
		{
			name:   "missing experience",
			params: map[string]any{"arrival": "plain"},
		},
		{
			name:   "bad experience",
			params: map[string]any{
				"arrival":    "plain",
				"experience": "desktop",
			},
		},
		{
			name: "unknown field",
			params: map[string]any{
				"arrival":    "plain",
				"experience": "editor",
				"drawing":    "x",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			payload := validPayload()
			payload["params"] = tc.params
			body, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			env, err := event.Parse(body)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if err := event.ValidateIngest(env); err == nil {
				t.Fatal("ValidateIngest: want error")
			}
		})
	}
}