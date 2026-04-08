package goeventsourcetestintegration

import (
	"time"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
)

// UserWasRegisteredV1 represents a goeventsource.DomainEvent for a user being registered.
type UserWasRegisteredV1 struct {
	Name  string
	Email string
}

// DomainEventName returns the name of the domain event.
func (u UserWasRegisteredV1) DomainEventName() goeventsource.DomainEventName {
	return "user_was_registered_v1"
}

// UserWasConfirmedV1 represents a goeventsource.DomainEvent for a user being confirmed.
type UserWasConfirmedV1 struct{}

// DomainEventName returns the name of the domain event.
func (u UserWasConfirmedV1) DomainEventName() goeventsource.DomainEventName {
	return "user_was_confirmed_v1"
}

// UserEmailWasChangedV1 represents a goeventsource.DomainEvent for a user's email being changed.
type UserEmailWasChangedV1 struct {
	Email string
}

// DomainEventName returns the name of the domain event.
func (u UserEmailWasChangedV1) DomainEventName() goeventsource.DomainEventName {
	return "user_email_was_changed_v1"
}

// NewEventOpt is a helper function that modifies a goeventsource.Event.
type NewEventOpt func(goeventsource.Event) goeventsource.Event

// NewUserWasRegisteredV1Event creates a new goeventsource.Event representing a UserWasRegisteredV1 event.
// It allows optional modifications to the event using the provided options.
func NewUserWasRegisteredV1Event(opts ...NewEventOpt) goeventsource.Event {
	opts = append([]NewEventOpt{func(e goeventsource.Event) goeventsource.Event {
		e.DomainEventName = UserWasRegisteredV1{}.DomainEventName()
		e.DomainEvent = UserWasRegisteredV1{
			Name:  "Luke",
			Email: "hi@luke.com",
		}
		return e
	}}, opts...)

	return NewEvent(opts...)
}

// NewUserWasConfirmedV1Event creates a new goeventsource.Event representing a UserWasConfirmedV1 event.
// It allows optional modifications to the event using the provided options.
func NewUserWasConfirmedV1Event(opts ...NewEventOpt) goeventsource.Event {
	opts = append([]NewEventOpt{func(e goeventsource.Event) goeventsource.Event {
		e.DomainEventName = UserWasConfirmedV1{}.DomainEventName()
		e.DomainEvent = UserWasConfirmedV1{}
		return e
	}}, opts...)

	return NewEvent(opts...)
}

// NewUserEmailWasChangedV1Event creates a new goeventsource.Event representing a UserEmailWasChangedV1 event.
// It allows optional modifications to the event using the provided options.
func NewUserEmailWasChangedV1Event(opts ...NewEventOpt) goeventsource.Event {
	opts = append([]NewEventOpt{func(e goeventsource.Event) goeventsource.Event {
		e.DomainEventName = UserEmailWasChangedV1{}.DomainEventName()
		e.DomainEvent = UserEmailWasChangedV1{
			Email: "hi@newluke.com",
		}
		return e
	}}, opts...)

	return NewEvent(opts...)
}

// NewEvent creates a new goeventsource.Event with the provided options.
func NewEvent(opts ...NewEventOpt) goeventsource.Event {
	ev := goeventsource.Event{
		ID:              uuid.New(),
		DomainEvent:     nil,
		DomainEventName: "",
		Version:         1,
		StreamID:        uuid.New(),
		StreamName:      UserAggregateName,
		OccurredAt:      time.Now(),
		Metadata:        goeventsource.Metadata{},
	}

	for i := range opts {
		ev = opts[i](ev)
	}

	return ev
}
