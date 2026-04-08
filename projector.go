package goeventsource

import (
	"context"
	"errors"
)

var (
	// ErrProjectorProject represents an error when attempting to project Events.
	ErrProjectorProject = errors.New("could not project events")

	// ErrProjectReaderRead represents an error when attempting to read read-model from the projected Events.
	ErrProjectReaderRead = errors.New("could not read read-model")
)

// Projector is an interface that creates projection from Event.
type Projector interface {
	Project(context.Context, ...Event) error
}

// ProjectReader is an interface that creates projection from Event and allows you to access them via the Read method.
type ProjectReader[K ID, T any] interface {
	Projector
	Read(context.Context, K) (T, error)
}
