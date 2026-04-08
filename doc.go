// Package goeventsource provides a set of interfaces and helper types for building event-sourced applications.
//
// Event sourcing is a pattern that captures all changes to an application's state as a sequence of events.
// These events are persisted and can be used to reconstruct the application's state at any given point in time.
//
// This library offers the following key components:
//
// - Aggregate Roots: The BaseRoot type simplifies event handling and versioning when embedded into domain aggregates.
//   By implementing the Applier interface, you can easily Apply domain events and maintain the state of the aggregate.
//
// - Event Store: The Store interface defines methods for appending and streaming events associated with a specific ID.
//   Implementations of the Store interface persist and retrieve events for different aggregates. The library provides
//   in-memory and PostgreSQL implementations out of the box, with more implementations planned for future releases.
//   The event store implementations also support enriching event metadata using EventStoreOpt, allowing users to add
//   runtime-based logic and additional context to event metadata (e.g., authentication user, tracing information).
//
// - Repository: The Repository interface provides a high-level abstraction for reading and writing to the event store.
//   It includes methods for reading the current state of an aggregate and writing new events. The in-memory repository
//   implementation supports automatic snapshots during state writes, eliminating the need to write separate projectors
//   for projections that are always in sync.
//
// - Snapshotting: The Snapshotter interface allows taking snapshots of aggregate roots. Snapshots capture the current
//   state of an aggregate, enabling more efficient loading and reducing the number of events to replay.
//
// - Projector: The Projector interface allows digesting Events and create/update projections based on that.
//
// Developers are encouraged to contribute to the project by implementing new storage backends or other components.
// Pull requests are welcome to expand the library's functionality and support additional event store implementations.
//
// By leveraging these components, developers can build event-sourced systems with robust auditing, versioning, and
// historical querying capabilities. Event sourcing aids debugging and ensures application state integrity.

package goeventsource
