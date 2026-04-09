package goeventsource

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

var (
	// ErrRootEncoder represents an error that occurs during Root encoding.
	ErrRootEncoder = errors.New("could not encode root")

	// ErrRootDecoder represents an error that occurs during Root decoding.
	ErrRootDecoder = errors.New("could not decode root")

	// ErrDomainEventEncoder represents an error that occurs during DomainEvent encoding.
	ErrDomainEventEncoder = errors.New("could not encode domain event")

	// ErrDomainEventDecoder represents an error that occurs during DomainEvent decoding.
	ErrDomainEventDecoder = errors.New("could not decode domain event")
)

// RootEncoder defines an interface for encoding Root.
type RootEncoder[K ID, V Root[K]] interface {
	Encode(V) ([]byte, error)
}

// RootDecoder defines an interface for decoding Root encoded data.
type RootDecoder[K ID, V Root[K]] interface {
	Decode([]byte, *V) error
}

// RootEncodeDecoder defines an interface that combines both RootEncoder and RootDecoder.
type RootEncodeDecoder[K ID, V Root[K]] interface {
	RootEncoder[K, V]
	RootDecoder[K, V]
}

// JSONRootEncodeDecoder represents an RootEncodeDecoder that encodes and decodes Root as JSON.
type JSONRootEncodeDecoder[K ID, V Root[K]] struct {
	FactoryFunc FactoryFunc[K, V]
}

// NewJSONRootEncodeDecoder an instance of a NewJSONRootEncodeDecoder.
func NewJSONRootEncodeDecoder[K ID, V Root[K]](factoryFunc FactoryFunc[K, V]) *JSONRootEncodeDecoder[K, V] {
	return &JSONRootEncodeDecoder[K, V]{
		FactoryFunc: factoryFunc,
	}
}

// Encode encodes a Root as JSON.
func (j *JSONRootEncodeDecoder[K, V]) Encode(root V) ([]byte, error) {
	snapshot := struct {
		ID      string `json:"id"`
		Version uint   `json:"version"`
		State   V      `json:"state"`
	}{
		ID:      root.rootID().String(),
		Version: uint(root.rootVersion()),
		State:   root,
	}

	var w bytes.Buffer
	if err := json.NewEncoder(&w).Encode(snapshot); err != nil {
		return nil, fmt.Errorf("%w: could not encode as JSON: %w", ErrRootEncoder, err)
	}

	return w.Bytes(), nil
}

// Decode decodes a JSON snapshot into *root. The snapshot envelope must match Encode (ID, Version, State);
// State is unmarshaled into the value pointed to by root (the same *V you would pass to Encode).
func (j *JSONRootEncodeDecoder[K, V]) Decode(b []byte, root *V) error {
	snapshot := struct {
		ID      K               `json:"id"`
		Version Version         `json:"version"`
		State   json.RawMessage `json:"state"`
	}{}

	if err := json.NewDecoder(bytes.NewReader(b)).Decode(&snapshot); err != nil {
		return fmt.Errorf("%w: could not decode snapshot as JSON: %w", ErrRootDecoder, err)
	}

	*root = j.FactoryFunc(snapshot.ID, snapshot.Version)
	if err := json.Unmarshal(snapshot.State, root); err != nil {
		return fmt.Errorf("%w: could not decode root as JSON: %w", ErrRootDecoder, err)
	}

	return nil
}

// DomainEventEncoder defines an interface for encoding DomainEvent.
type DomainEventEncoder interface {
	Encode(Event) ([]byte, error)
}

// DomainEventDecoder defines an interface for decoding DomainEvent encoded data into Event.
type DomainEventDecoder interface {
	Decode([]byte, *Event) error
}

// DomainEventEncodeDecoder defines an interface that combines both DomainEventEncoder and DomainEventDecoder.
type DomainEventEncodeDecoder interface {
	DomainEventEncoder
	DomainEventDecoder
}

// DomainEventEncodeDecoderWrapper wraps multiple DomainEventEncodeDecoder for different event names.
type DomainEventEncodeDecoderWrapper struct {
	eventNameToEncDec map[DomainEventName]DomainEventEncodeDecoder
}

// NewDomainEventEncodeDecoderWrapper an instance of a DomainEventEncodeDecoderWrapper.
func NewDomainEventEncodeDecoderWrapper(eventNameToEncDec map[DomainEventName]DomainEventEncodeDecoder) *DomainEventEncodeDecoderWrapper {
	return &DomainEventEncodeDecoderWrapper{
		eventNameToEncDec: eventNameToEncDec,
	}
}

// Encode encodes a DomainEvent using the corresponding DomainEventEncodeDecoder based on the Event rootName.
func (w *DomainEventEncodeDecoderWrapper) Encode(e Event) ([]byte, error) {
	enc, ok := w.eventNameToEncDec[e.DomainEventName]
	if !ok {
		return nil, fmt.Errorf("%w: unknown event name %q", ErrDomainEventEncoder, e.DomainEventName)
	}

	return enc.Encode(e)
}

// Decode decodes a byte slice into an Event using the corresponding DomainEventEncodeDecoder based on the Event rootName.
func (w *DomainEventEncodeDecoderWrapper) Decode(b []byte, e *Event) error {
	dec, ok := w.eventNameToEncDec[e.DomainEventName]
	if !ok {
		return fmt.Errorf("%w: unknown event name %q", ErrDomainEventDecoder, e.DomainEventName)
	}

	return dec.Decode(b, e)
}

// JSONDomainEventEncodeDecoder represents an DomainEventEncodeDecoder that encodes and decodes DomainEvent as JSON.
type JSONDomainEventEncodeDecoder[E DomainEvent] struct{}

// NewJSONDomainEventEncodeDecoder an instance of a JSONDomainEventEncodeDecoder.
func NewJSONDomainEventEncodeDecoder[E DomainEvent]() *JSONDomainEventEncodeDecoder[E] {
	return &JSONDomainEventEncodeDecoder[E]{}
}

// Encode encodes a DomainEvent as JSON.
func (j *JSONDomainEventEncodeDecoder[E]) Encode(e Event) ([]byte, error) {
	var w bytes.Buffer
	if err := json.NewEncoder(&w).Encode(e.DomainEvent); err != nil {
		return nil, fmt.Errorf("%w: could not encode as JSON: %w", ErrDomainEventEncoder, err)
	}

	return w.Bytes(), nil
}

// Decode decodes a JSON encoded DomainEvent into an Event.
func (j *JSONDomainEventEncodeDecoder[E]) Decode(b []byte, ev *Event) error {
	var domainEv E
	if err := json.NewDecoder(bytes.NewReader(b)).Decode(&domainEv); err != nil {
		return fmt.Errorf("%w: could not decode as JSON: %w", ErrDomainEventDecoder, err)
	}

	ev.DomainEvent = domainEv
	return nil
}
