package goeventsourcetest

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
)

// EventOpt is a helper function that modifies a goeventsource.Event.
type EventOpt func(goeventsource.Event) goeventsource.Event

// WithIDOpt returns a EventOpt that changes the rootID of a goeventsource.Event
func WithIDOpt(id goeventsource.ID) EventOpt {
	return func(e goeventsource.Event) goeventsource.Event {
		e.ID = id
		return e
	}
}

// WithDomainEventOpt returns a EventOpt that changes the DomainEvent of a goeventsource.Event
func WithDomainEventOpt(ev goeventsource.DomainEvent) EventOpt {
	return func(e goeventsource.Event) goeventsource.Event {
		e.DomainEvent = ev
		return e
	}
}

// WithDomainEventNameOpt returns a EventOpt that changes the DomainEventName of a goeventsource.Event
func WithDomainEventNameOpt(name goeventsource.DomainEventName) EventOpt {
	return func(e goeventsource.Event) goeventsource.Event {
		e.DomainEventName = name
		return e
	}
}

// WithVersionOpt returns a EventOpt that changes the Version of a goeventsource.Event
func WithVersionOpt(v goeventsource.Version) EventOpt {
	return func(e goeventsource.Event) goeventsource.Event {
		e.Version = v
		return e
	}
}

// WithStreamIDOpt returns a EventOpt that changes the StreamID of a goeventsource.Event
func WithStreamIDOpt(id goeventsource.ID) EventOpt {
	return func(e goeventsource.Event) goeventsource.Event {
		e.StreamID = id
		return e
	}
}

// WithStreamNameOpt returns a EventOpt that changes the StreamName of a goeventsource.Event
func WithStreamNameOpt(name string) EventOpt {
	return func(e goeventsource.Event) goeventsource.Event {
		e.StreamName = name
		return e
	}
}

// WithOccurredAtOpt returns a EventOpt that changes the OccurredAt of a goeventsource.Event
func WithOccurredAtOpt(t time.Time) EventOpt {
	return func(e goeventsource.Event) goeventsource.Event {
		e.OccurredAt = t
		return e
	}
}

// WithMetadataOpt returns a EventOpt that changes the Metadata of a goeventsource.Event
func WithMetadataOpt(md goeventsource.Metadata) EventOpt {
	return func(e goeventsource.Event) goeventsource.Event {
		e.Metadata = md
		return e
	}
}

// NewEvent creates an empty generic goeventsource.Event.
// It is configurable with the provided EventOpt options.
func NewEvent(opts ...EventOpt) goeventsource.Event {
	ev := goeventsource.Event{
		ID:              uuid.New(),
		DomainEvent:     nil,
		DomainEventName: goeventsource.DomainEventName(uuid.NewString()),
		Version:         1,
		StreamID:        uuid.New(),
		StreamName:      uuid.NewString(),
		OccurredAt:      time.Now(),
		Metadata:        goeventsource.Metadata{},
	}

	for i := range opts {
		ev = opts[i](ev)
	}

	return ev
}

// DomainEventOpt is a helper function that modifies GenericDomainEvent.
type DomainEventOpt func(GenericDomainEvent) GenericDomainEvent

// WithNameOpt returns a DomainEventOpt that changes the name of GenericDomainEvent
func WithNameOpt(name goeventsource.DomainEventName) DomainEventOpt {
	return func(e GenericDomainEvent) GenericDomainEvent {
		e.Name = name
		return e
	}
}

// WithDataOpt returns a DomainEventOpt that changes the data of a GenericDomainEvent
func WithDataOpt(data map[string]string) DomainEventOpt {
	return func(e GenericDomainEvent) GenericDomainEvent {
		e.Data = data
		return e
	}
}

// GenericDomainEvent represents a configurable implementation of a goeventsource.DomainEvent
// It should only be used for testing purposes
type GenericDomainEvent struct {
	Name goeventsource.DomainEventName
	Data map[string]string
}

// DomainEventName returns the configured GenericDomainEvent Name
func (g GenericDomainEvent) DomainEventName() goeventsource.DomainEventName {
	return g.Name
}

// NewGenericDomainEvent creates a configurable generic goeventsource.DomainEvent.
// It is configurable with the provided inputs.
func NewGenericDomainEvent(opts ...DomainEventOpt) GenericDomainEvent {
	ev := GenericDomainEvent{
		Name: goeventsource.DomainEventName(uuid.NewString()),
		Data: map[string]string{},
	}

	for i := range opts {
		ev = opts[i](ev)
	}

	return ev
}

// EventsMatcher is a helper function for testing whether two goeventsource.Events match.
// It verifies each event using the EventMatcher function.
func EventsMatcher(t testing.TB, got, want goeventsource.Events) {
	t.Helper()

	if len(got) != len(want) {
		t.Error("streamed events length was not matched")
		t.Errorf("got: %d", len(got))
		t.Errorf("want: %d", len(want))
		return
	}

	for i := range got {
		EventMatcher(t, got[i], want[i])
	}
}

// EventMatcher is a helper function for testing whether two goeventsource.Event match.
// It compares each property of the events and if any property of the events does not match,
// an error is reported and the test will fail.
func EventMatcher(t testing.TB, got, want goeventsource.Event) {
	t.Helper()

	if got.ID.String() != want.ID.String() {
		t.Errorf("event property ID was not matched")
	}
	if !reflect.DeepEqual(got.DomainEvent, want.DomainEvent) {
		t.Errorf("event property DomainEvent was not matched")
	}
	if got.DomainEventName != want.DomainEventName {
		t.Errorf("event property DomainEventName was not matched")
	}
	if got.Version != want.Version {
		t.Errorf("event property Version was not matched")
	}
	if got.StreamID.String() != want.StreamID.String() {
		t.Errorf("event property StreamID was not matched")
	}
	if got.StreamName != want.StreamName {
		t.Errorf("event property StreamName was not matched")
	}
	if delta := want.OccurredAt.UTC().Sub(got.OccurredAt.UTC()); delta > 5*time.Second || delta < -5*time.Second {
		t.Errorf("event property OccurredAt was not matched")
	}
	if !metadataMatcher(got.Metadata, want.Metadata) {
		t.Errorf("event property Metadata was not matched")
	}

	if t.Failed() {
		t.Errorf("events were not matched")
		t.Errorf("got: %#v", got)
		t.Errorf("want: %#v", want)
		return
	}
}

// IdempotentEventsMatcher is a helper function for testing whether two goeventsource.Events match.
// It verifies each event using the IdempotentEventMatcher function.
func IdempotentEventsMatcher(t testing.TB, got, want goeventsource.Events) {
	t.Helper()

	if len(got) != len(want) {
		t.Error("streamed events length was not matched")
		t.Errorf("got: %d", len(got))
		t.Errorf("want: %d", len(want))
		return
	}

	for i := range got {
		IdempotentEventMatcher(t, got[i], want[i])
	}
}

// IdempotentEventMatcher is a helper function for testing whether two goeventsource.Event match ignoring generated identifiers.
// It compares each property of the events, ignoring the rootID and StreamID.
// If any property of the events does not match, an error is reported and the test will fail.
func IdempotentEventMatcher(t testing.TB, got, want goeventsource.Event) {
	t.Helper()

	if !reflect.DeepEqual(got.DomainEvent, want.DomainEvent) {
		t.Errorf("event property DomainEvent was not matched")
	}
	if got.DomainEventName != want.DomainEventName {
		t.Errorf("event property DomainEventName was not matched")
	}
	if got.Version != want.Version {
		t.Errorf("event property Version was not matched")
	}
	if got.StreamName != want.StreamName {
		t.Errorf("event property StreamName was not matched")
	}
	if !metadataMatcher(got.Metadata, want.Metadata) {
		t.Errorf("event property Metadata was not matched")
	}

	if t.Failed() {
		t.Errorf("events were not matched")
		t.Errorf("got: %#v", got)
		t.Errorf("want: %#v", want)
		return
	}
}

func metadataMatcher(got, want goeventsource.Metadata) bool {
	if len(got) != len(want) {
		return false
	}

	for gotK, gotV := range got {
		wantV, ok := want[gotK]
		if !ok || gotV != wantV {
			return false
		}
	}

	return true
}
