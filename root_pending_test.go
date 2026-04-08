package goeventsource_test

import (
	"testing"

	"github.com/goeventsource/goeventsource"
	"github.com/goeventsource/goeventsource/goeventsourcetest/goeventsourcetestintegration"
)

func TestBaseRoot_PeekEvents_preservesQueueUntilFlush(t *testing.T) {
	u := goeventsourcetestintegration.Register("a", "b@c")
	pending := goeventsource.PeekEvents(u)
	if len(pending) != 1 {
		t.Fatalf("pending: got %d want 1", len(pending))
	}
	if len(goeventsource.PeekEvents(u)) != 1 {
		t.Fatal("second PeekEvents should still see queued events")
	}
	goeventsource.FlushEvents(u)
	if len(goeventsource.PeekEvents(u)) != 0 {
		t.Fatal("after FlushEvents, peek should be empty")
	}
}

func TestBaseRoot_PeekEvents_metadataCopy(t *testing.T) {
	u := goeventsourcetestintegration.Register("n", "e@e")
	evs := goeventsource.PeekEvents(u)
	if len(evs) != 1 || evs[0].Metadata == nil {
		t.Fatalf("unexpected pending: %#v", evs)
	}
	evs[0].Metadata["x"] = "mutated"
	evs2 := goeventsource.PeekEvents(u)
	if got := evs2[0].Metadata["x"]; got != "" {
		t.Fatalf("mutating returned copy should not affect queue metadata: got %q", got)
	}
}
