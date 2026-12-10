package app

import (
	"context"
	"fmt"
	"sort"

	"github.com/peterhoward42/dxact-observe/internal/event"
)

// LoadStoredEvents lists and reads every stored envelope through the store
// boundary, then returns them ordered by ascending event time. When two events
// share the same timestamp, lexicographical object name breaks the tie.
func (a *Application) LoadStoredEvents(
	ctx context.Context,
) ([]event.Envelope, error) {
	names, err := a.deps.Store.ObjectNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("list stored objects: %w", err)
	}
	events, err := a.deps.Store.ReadMany(ctx, names)
	if err != nil {
		return nil, fmt.Errorf("read stored objects: %w", err)
	}

	type named struct {
		name string
		env  event.Envelope
	}
	items := make([]named, len(names))
	for i := range names {
		items[i] = named{name: names[i], env: events[i]}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].env.Time.Equal(items[j].env.Time) {
			return items[i].name < items[j].name
		}
		return items[i].env.Time.Before(items[j].env.Time)
	})
	out := make([]event.Envelope, len(items))
	for i, item := range items {
		out[i] = item.env
	}
	return out, nil
}
