package goeventsourcetestintegration_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
	. "github.com/goeventsource/goeventsource/goeventsourcetest/goeventsourcetestintegration"
)

func TestNewEvent(t *testing.T) {
	id := uuid.New()
	streamID := uuid.New()
	streamName := uuid.New().String()
	occurredAt := time.Now()
	metadata := goeventsource.Metadata{"key": "value"}

	ev := NewEvent(func(ev goeventsource.Event) goeventsource.Event {
		ev.ID = id
		ev.StreamID = streamID
		ev.StreamName = streamName
		ev.OccurredAt = occurredAt
		ev.Metadata = metadata
		return ev
	})

	if ev.ID != id {
		t.Error("event id was not matched")
		t.Errorf("got: %s", ev.ID)
		t.Fatalf("want: %s", id)
	}
	if ev.Version != 1 {
		t.Error("event version was not matched")
		t.Errorf("got: %d", ev.Version)
		t.Fatalf("want: %d", 1)
	}
	if ev.StreamID != streamID {
		t.Error("event streamID was not matched")
		t.Errorf("got: %s", ev.StreamID)
		t.Fatalf("want: %s", streamID)
	}
	if ev.StreamName != streamName {
		t.Error("event streamName was not matched")
		t.Errorf("got: %s", ev.StreamName)
		t.Fatalf("want: %s", streamName)
	}
	if ev.OccurredAt != occurredAt {
		t.Error("event occurredAt was not matched")
		t.Errorf("got: %s", ev.OccurredAt)
		t.Fatalf("want: %s", occurredAt)
	}
	if !reflect.DeepEqual(ev.Metadata, metadata) {
		t.Error("event metadata was not matched")
		t.Errorf("got: %s", ev.Metadata)
		t.Fatalf("want: %s", metadata)
	}
}
