package goeventsource

import (
	"context"
	"errors"
	"fmt"
)

var (
	ErrSnapshotterWrite        = errors.New("could not write a snapshot root")
	ErrSnapshotterRead         = errors.New("could not read a snapshot root")
	ErrSnapshotterReadNotFound = fmt.Errorf("%w: not found", ErrSnapshotterRead)
)

// Snapshotter is an interface for reading from a snapshots of a Root.
// The WriteSnapshot method will decide whether to snapshot the current root or not
type Snapshotter[K ID, V Root[K]] interface {
	WriteSnapshot(context.Context, V) error
	ReadSnapshot(context.Context, K) (V, error)
}

// SnapshotterWriteStrategy represents a function that determines whether an aggregate Root should be snapshot.
type SnapshotterWriteStrategy[K ID, V Root[K]] func(V) bool

// SnapshotterWriteStrategyAlways returns a SnapshotterWriteStrategy that will always snapshot the aggregate
func SnapshotterWriteStrategyAlways[K ID, V Root[K]]() SnapshotterWriteStrategy[K, V] {
	return func(_ V) bool {
		return true
	}
}

// SnapshotterWriteStrategyNever returns a SnapshotterWriteStrategy that will never snapshot the aggregate
func SnapshotterWriteStrategyNever[K ID, V Root[K]]() SnapshotterWriteStrategy[K, V] {
	return func(_ V) bool {
		return false
	}
}

// SnapshotterWriteStrategyByVersionStep returns a SnapshotterWriteStrategy that snapshots the aggregate
// after every rootVersion divisible by the given step.
func SnapshotterWriteStrategyByVersionStep[K ID, V Root[K]](every Version) SnapshotterWriteStrategy[K, V] {
	if every == 0 {
		panic("goeventsource: SnapshotterWriteStrategyByVersionStep called with every == 0")
	}
	return func(root V) bool {
		return RootVersion(root) > 0 && RootVersion(root)%every == 0
	}
}
