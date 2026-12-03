package event

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// TypeApplicationOpened is the only event type accepted on the Phase 1 ingest
// slice. Additional types require a contract change in dxact-draw first.
const TypeApplicationOpened = "Application opened"

var (
	allowedArrivals    = map[string]struct{}{"plain": {}, "deep_link": {}}
	allowedExperiences = map[string]struct{}{"viewer": {}, "editor": {}}
)

// ValidateIngest checks event-specific params for types in the frozen Phase 1
// slice. Call after Parse succeeds.
func ValidateIngest(envelope Envelope) error {
	switch envelope.Type {
	case TypeApplicationOpened:
		return validateApplicationOpenedParams(envelope.Params)
	default:
		return fmt.Errorf("unsupported event type %q", envelope.Type)
	}
}

type applicationOpenedParams struct {
	Arrival    string `json:"arrival"`
	Experience string `json:"experience"`
}

func validateApplicationOpenedParams(raw json.RawMessage) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	var params applicationOpenedParams
	if err := dec.Decode(&params); err != nil {
		return fmt.Errorf("Application opened params: %w", err)
	}
	if err := requireAllowed(
		"arrival",
		params.Arrival,
		allowedArrivals,
	); err != nil {
		return err
	}
	if err := requireAllowed(
		"experience",
		params.Experience,
		allowedExperiences,
	); err != nil {
		return err
	}
	return nil
}

func requireAllowed(
	name, value string,
	allowed map[string]struct{},
) error {
	if value == "" {
		return fmt.Errorf(
			"Application opened params: %s is required",
			name,
		)
	}
	if _, ok := allowed[value]; !ok {
		return fmt.Errorf(
			"Application opened params: %s must be one of the allowed values",
			name,
		)
	}
	return nil
}