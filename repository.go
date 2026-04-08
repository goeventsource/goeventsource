package goeventsource

import (
	"context"
	"errors"
	"fmt"
)

var (
	// ErrRepositoryWrite represents an error when writing to a Repository.
	ErrRepositoryWrite = errors.New("could not write to repository")

	// ErrRepositoryRead represents an error when reading from a Repository.
	ErrRepositoryRead = errors.New("could not read from repository")

	// ErrRepositoryReadNotFound represents a "not found" error when reading from a Repository.
	ErrRepositoryReadNotFound = fmt.Errorf("%w: not found", ErrRepositoryRead)
)

// FactoryFunc is a function type used as a factory for creating Root with only the ID set.
type FactoryFunc[K ID, V Root[K]] func(K, Version) V

// Repository is an interface that defines the basic read and write operations for a Root.
//
// Write implementations use [PeekEvents] to hand off pending events to the Store, then [FlushEvents]
// only after a successful append. If Write returns an error, pending events remain on the root so the caller
// can retry; RootVersion may already reflect uncommitted events—reload from the store if you need consistency
// with persisted history.
type Repository[K ID, V Root[K]] interface {
	Read(context.Context, K) (V, error)
	Write(context.Context, V) error
}
