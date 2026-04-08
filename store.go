package goeventsource

import (
	"context"
	"errors"
	"fmt"
)

var (
	// ErrStoreAppend represents an error when attempting to append Events to the Store.
	ErrStoreAppend = errors.New("could not append to store")

	// ErrStoreAppendVersionConflict represents an error when attempting to append an Event to the Store
	// with a rootVersion already stored.
	ErrStoreAppendVersionConflict = fmt.Errorf("%w: rootVersion conflict", ErrStoreAppend)

	// ErrStoreStream represents an error when attempting to stream Events from the Store.
	ErrStoreStream = errors.New("could not stream from store")

	// ErrStoreStreamEmpty is returned when Stream finds no events matching the filter (including when
	// every event is below StoreStreamFilter.From).
	ErrStoreStreamEmpty = fmt.Errorf("%w: empty", ErrStoreStream)

	storeStreamNoFilter = StoreStreamFilter{From: 0}
)

// StoreStreamNoFilter returns a default StoreStreamFilter that allows streaming events from the very beginning.
func StoreStreamNoFilter() StoreStreamFilter {
	return storeStreamNoFilter
}

// StoreAppendOpt represents an optional function for decorating Metadata of an Event before being added to a Store.
type StoreAppendOpt func(context.Context, Metadata) Metadata

// StoreStreamFilter selects which events Stream returns. From is the minimum event Version to include
// (inclusive); implementations must treat Version 0 as “no lower bound” only if they document it—
// the reference PostgreSQL store uses SQL "version >= From" with From 0 meaning all versions.
type StoreStreamFilter struct{ From Version }

// Store is an interface for storing and retrieving Events.
type Store[K ID] interface {
	Append(context.Context, ...Event) error
	Stream(context.Context, K, StoreStreamFilter) (Events, error)
}
