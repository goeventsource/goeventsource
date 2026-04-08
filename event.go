package goeventsource

import "time"

// DomainEventName represent a DomainEvent name
type DomainEventName string

// Events represent a slice of Event
type Events []Event

// Event represents an event in the system.
type Event struct {
	ID              ID
	DomainEvent     DomainEvent
	DomainEventName DomainEventName
	Version         Version
	StreamID        ID
	StreamName      string
	OccurredAt      time.Time
	Metadata        Metadata
}

// DomainEvent represents a domain event.
type DomainEvent interface {
	DomainEventName() DomainEventName
}

// Metadata represent a key-value storage for additional information related to the event
// This can be used to add information such as trace/span IDs, the user ID that performed the operation, and more.
type Metadata map[string]string
