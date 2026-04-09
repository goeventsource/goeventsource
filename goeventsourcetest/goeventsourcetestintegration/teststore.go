package goeventsourcetestintegration

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
	"github.com/goeventsource/goeventsource/goeventsourcetest"
)

const (
	wantThreeStreamedEvents = 3
	streamFromVersionTwo    = 2
	wantTwoStreamedEvents   = 2
	concurrentAppendRacers  = 10
)

// TestStore is a helper function for testing the behavior of an event store.
// It verifies various scenarios related to appending and streaming events.
//
// The function expects a goeventsource.Store implementation to be passed as a parameter for testing.
// It uses the provided event store to perform the necessary operations and validate the results.
func TestStore(t *testing.T, s goeventsource.Store[uuid.UUID]) {
	t.Run("append_and_stream_single_event", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		streamID := uuid.New()
		streamName := UserAggregateName

		userWasRegistered := NewUserWasRegisteredV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			return ev
		})

		if err := s.Append(ctx, userWasRegistered); err != nil {
			t.Fatalf("event was not appended: %s", err)
		}

		evs, err := s.Stream(ctx, streamID, goeventsource.StoreStreamNoFilter())
		if err != nil {
			t.Fatalf("events were not streamed: %s", err)
		}

		goeventsourcetest.EventsMatcher(t, evs, goeventsource.Events{userWasRegistered})
	})

	t.Run("append_and_stream_multiple_events", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		streamID := uuid.New()
		streamName := UserAggregateName

		userWasRegistered := NewUserWasRegisteredV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 1
			return ev
		})
		userWasConfirmed := NewUserWasConfirmedV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 2
			return ev
		})
		userEmailWasChanged := NewUserEmailWasChangedV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 3
			return ev
		})

		if err := s.Append(ctx, userWasRegistered, userWasConfirmed, userEmailWasChanged); err != nil {
			t.Fatalf("event was not appended: %s", err)
		}

		evs, err := s.Stream(ctx, streamID, goeventsource.StoreStreamNoFilter())
		if err != nil {
			t.Fatalf("events were not streamed: %s", err)
		}

		if len(evs) != wantThreeStreamedEvents {
			t.Fatalf("stremed events length was not matched: %d", len(evs))
		}

		goeventsourcetest.EventsMatcher(t, evs, goeventsource.Events{userWasRegistered, userWasConfirmed, userEmailWasChanged})
	})

	t.Run("append_conflicting_events", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		streamID := uuid.New()
		streamName := UserAggregateName

		userWasRegistered := NewUserWasRegisteredV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 1
			return ev
		})

		userWasConfirmed := NewUserWasConfirmedV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 1
			return ev
		})
		if err := s.Append(ctx, userWasRegistered, userWasConfirmed); !errors.Is(err, goeventsource.ErrStoreAppendVersionConflict) {
			t.Fatalf("event was appended or doesn't match the error: %s", err)
		}
	})

	t.Run("append_multiple_events_and_stream_the_last_two", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		streamID := uuid.New()
		streamName := UserAggregateName

		userWasRegistered := NewUserWasRegisteredV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 1
			return ev
		})
		userWasConfirmed := NewUserWasConfirmedV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 2
			return ev
		})
		userEmailWasChanged := NewUserEmailWasChangedV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 3
			return ev
		})

		if err := s.Append(ctx, userWasRegistered, userWasConfirmed, userEmailWasChanged); err != nil {
			t.Fatalf("event was not appended: %s", err)
		}

		evs, err := s.Stream(ctx, streamID, goeventsource.StoreStreamFilter{From: streamFromVersionTwo})
		if err != nil {
			t.Fatalf("events were not streamed: %s", err)
		}

		if len(evs) != wantTwoStreamedEvents {
			t.Fatalf("stremed events length was not matched: %d", len(evs))
		}

		goeventsourcetest.EventsMatcher(t, evs, goeventsource.Events{userWasConfirmed, userEmailWasChanged})
	})

	t.Run("stream_from_an_empty_one", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		streamID := uuid.New()

		evs, err := s.Stream(ctx, streamID, goeventsource.StoreStreamNoFilter())
		if !errors.Is(err, goeventsource.ErrStoreStreamEmpty) {
			t.Fatalf("event stream was found: %s", err)
		}

		if len(evs) != 0 {
			t.Fatalf("stremed events length was not matched: %d", len(evs))
		}
	})

	t.Run("append_on_canceled_context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if err := s.Append(ctx, goeventsource.Event{}); !errors.Is(err, context.Canceled) {
			t.Fatalf("event was appended: %s", err)
		}
	})

	t.Run("stream_on_canceled_context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		evs, err := s.Stream(ctx, uuid.New(), goeventsource.StoreStreamNoFilter())
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("event was streamed: %s", err)
		}

		if len(evs) != 0 {
			t.Fatalf("stremed events length was not matched: %d", len(evs))
		}
	})
}

// TestStoreConcurrentAppend verifies that concurrent Append calls racing for the same
// expected stream version result in exactly one success and version conflicts for the rest.
func TestStoreConcurrentAppend(t *testing.T, s goeventsource.Store[uuid.UUID]) {
	t.Run("concurrent_append_same_expected_version", func(t *testing.T) {
		ctx := context.Background()

		streamID := uuid.New()
		streamName := UserAggregateName

		initial := NewUserWasRegisteredV1Event(func(ev goeventsource.Event) goeventsource.Event {
			ev.StreamID = streamID
			ev.StreamName = streamName
			ev.Version = 1
			return ev
		})
		if err := s.Append(ctx, initial); err != nil {
			t.Fatalf("initial event was not appended: %s", err)
		}

		errCh := make(chan error, concurrentAppendRacers)
		var wg sync.WaitGroup
		wg.Add(concurrentAppendRacers)
		for range concurrentAppendRacers {
			go func() {
				defer wg.Done()
				ev := NewUserWasConfirmedV1Event(func(e goeventsource.Event) goeventsource.Event {
					e.StreamID = streamID
					e.StreamName = streamName
					e.Version = 2
					return e
				})
				errCh <- s.Append(ctx, ev)
			}()
		}
		wg.Wait()
		close(errCh)

		var successes, conflicts int
		for err := range errCh {
			switch {
			case err == nil:
				successes++
			case errors.Is(err, goeventsource.ErrStoreAppendVersionConflict):
				conflicts++
			default:
				t.Fatalf("unexpected append error: %s", err)
			}
		}

		if successes != 1 {
			t.Fatalf("want exactly 1 successful append, got %d", successes)
		}
		if conflicts != concurrentAppendRacers-1 {
			t.Fatalf("want %d version conflicts, got %d", concurrentAppendRacers-1, conflicts)
		}

		evs, err := s.Stream(ctx, streamID, goeventsource.StoreStreamNoFilter())
		if err != nil {
			t.Fatalf("events were not streamed: %s", err)
		}
		if len(evs) != 2 {
			t.Fatalf("want 2 events in stream, got %d", len(evs))
		}
		goeventsourcetest.EventMatcher(t, evs[0], initial)
		goeventsourcetest.IdempotentEventMatcher(t, evs[1], NewUserWasConfirmedV1Event(func(e goeventsource.Event) goeventsource.Event {
			e.StreamID = streamID
			e.StreamName = streamName
			e.Version = 2
			return e
		}))
	})
}
