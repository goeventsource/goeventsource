package goeventsource

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	// Ensure BaseRoot implements Root at compile time
	_ Root[ID] = &BaseRoot[ID]{}
)

// ID represents a unique identifier.
type ID fmt.Stringer

// Version represent a Root version
type Version uint

// Name represent a Root name
type Name string

// String returns the Name as string
func (n Name) String() string {
	return string(n)
}

// RootID returns the current Root ID.
func RootID[K ID](r Root[K]) K {
	return r.rootID()
}

// RootVersion returns the current Root Version.
func RootVersion[K ID](r Root[K]) Version {
	return r.rootVersion()
}

// RootName returns the current Root Name.
func RootName[K ID](r Root[K]) Name {
	return r.rootName()
}

// CloneMetadata returns a shallow copy of md suitable for handing off pending events to a Store.
func CloneMetadata(md Metadata) Metadata {
	if md == nil {
		return nil
	}
	c := make(Metadata, len(md))
	for k, v := range md {
		c[k] = v
	}
	return c
}

// EventPusher is an interface for pushing Events to an Applier.
type EventPusher[K ID] interface {
	push(Applier[K], Event)
}

// PushEvents pushes Events to the given EventPusher.
func PushEvents[K ID](r Root[K], evs Events) {
	for i := range evs {
		r.push(r, evs[i])
	}
}

// Recorder is an interface for recording one or more DomainEvent.
type Recorder[K ID] interface {
	record(Applier[K], ...DomainEvent)
}

// Record records one or more DomainEvent to the given Root.
func Record[K ID](r Root[K], evs ...DomainEvent) {
	r.record(r, evs...)
}

// Applier is an interface for applying a DomainEvent to an aggregate Root.
type Applier[K ID] interface {
	Apply(DomainEvent)
}

// eventPeeker is the internal shape for reading the pending event queue without clearing it.
type eventPeeker interface {
	peekEvents() Events
}

// eventFlusher is the internal shape for clearing the pending event queue after a successful append.
type eventFlusher interface {
	flushEvents()
}

// PeekEvents returns a defensive copy of events queued by Record but not yet flushed to the store.
// It does not clear the queue; call [FlushEvents] after a successful [Store.Append].
func PeekEvents(e eventPeeker) Events {
	return e.peekEvents()
}

// FlushEvents clears pending events after the store has successfully appended them.
// Warning: This should only be used from internal code. Ideally in the future this will not be exposed.
func FlushEvents(e eventFlusher) {
	e.flushEvents()
}

// Root is an interface that represents an aggregate root.
type Root[K ID] interface {
	rootID() K
	rootName() Name
	rootVersion() Version
	Recorder[K]
	Applier[K]
	eventPeeker
	eventFlusher
	EventPusher[K]
}

// BaseRoot is an embeddable helper for simplifying the implementation of domain aggregates.
// When this type is embedded to a domain aggregate, the only interface you need to implement is the Applier
type BaseRoot[K ID] struct {
	id     K
	name   Name
	ver    Version
	events Events

	mu sync.Mutex
}

// NewBase creates a new instance of BaseRoot.
func NewBase[K ID](id K, name Name, ver Version) *BaseRoot[K] {
	return &BaseRoot[K]{id: id, name: name, ver: ver}
}

// rootID returns the ID of a BaseRoot.
//
//nolint:unused // Root implementation; invoked through interface embedding
func (b *BaseRoot[K]) rootID() K {
	return b.id
}

// rootName returns the current BaseRoot's Name.
//
//nolint:unused // Root implementation; invoked through interface embedding
func (b *BaseRoot[K]) rootName() Name {
	return b.name
}

// rootVersion returns the current version of a BaseRoot.
//
//nolint:unused // Root implementation; invoked through interface embedding
func (b *BaseRoot[K]) rootVersion() Version {
	return b.ver
}

// record applies domain events and updates version and in-memory event history.
// Version advances immediately; if Repository.Write later fails to append, pending events remain
// (see [PeekEvents]) but RootVersion may be ahead of the store—reload from the store when needed.
//
//nolint:unused // Recorder implementation; invoked via [Record] through Root embedding
func (b *BaseRoot[K]) record(apl Applier[K], evs ...DomainEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for i := range evs {
		ev := Event{
			ID:              uuid.New(),
			DomainEvent:     evs[i],
			DomainEventName: evs[i].DomainEventName(),
			Version:         b.ver + 1,
			StreamID:        b.id,
			StreamName:      string(b.name),
			OccurredAt:      time.Now(),
			Metadata:        map[string]string{},
		}

		apl.Apply(ev.DomainEvent)

		b.ver = ev.Version
		b.events = append(b.events, ev)
	}
}

// Apply is a no-op default; embed BaseRoot and override this method to apply domain events to your aggregate state.
func (b *BaseRoot[K]) Apply(DomainEvent) {}

// peekEvents returns a copy of queued events for append; the queue is unchanged.
func (b *BaseRoot[K]) peekEvents() Events {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.events) == 0 {
		return nil
	}
	out := make(Events, len(b.events))
	copy(out, b.events)
	for i := range out {
		out[i].Metadata = CloneMetadata(out[i].Metadata)
	}
	return out
}

// flushEvents clears pending events after successful persistence.
func (b *BaseRoot[K]) flushEvents() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = nil
}

// push applies a persisted event to the aggregate after a successful store append.
//
//nolint:unused // EventPusher implementation; invoked through Root embedding
func (b *BaseRoot[K]) push(apl Applier[K], ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.ver = ev.Version
	apl.Apply(ev.DomainEvent)
}
