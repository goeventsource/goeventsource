package goeventsourcetestintegration

import (
	"github.com/goeventsource/goeventsource"
)

// NewJSONEncodeDecoder creates a new JSON encode/decode implementation for the domain events.
// It maps each domain event name to its respective JSON encode/decode implementation and wraps them
// using the goeventsource.NewDomainEventEncodeDecoderWrapper function.
func NewJSONEncodeDecoder() goeventsource.DomainEventEncodeDecoder {
	return goeventsource.NewDomainEventEncodeDecoderWrapper(map[goeventsource.DomainEventName]goeventsource.DomainEventEncodeDecoder{
		UserWasRegisteredV1{}.DomainEventName():   goeventsource.NewJSONDomainEventEncodeDecoder[UserWasRegisteredV1](),
		UserWasConfirmedV1{}.DomainEventName():    goeventsource.NewJSONDomainEventEncodeDecoder[UserWasConfirmedV1](),
		UserEmailWasChangedV1{}.DomainEventName(): goeventsource.NewJSONDomainEventEncodeDecoder[UserEmailWasChangedV1](),
	})
}
