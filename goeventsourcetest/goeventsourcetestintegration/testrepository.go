package goeventsourcetestintegration

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
	"github.com/goeventsource/goeventsource/goeventsourcetest"
)

const (
	testUserName        = "Luke"
	testUserEmail       = "hi@luke.com"
	concurrentEmailRPCs = 1000
	// register + confirm + one email-change event per concurrent goroutine
	expectedEventCountAfterConcurrent = 1002
	firstEmailChangeVersionOffset     = 3
)

// TestRepository is a helper function for testing the behavior of a goeventsource.Repository.
// It verifies various scenarios related to read/write aggregates.
//
// The function expects a goeventsource.Repository implementation to be passed as a parameter for testing.
// It uses the provided repo to perform the necessary operations and validate the results.
//
//nolint:gocyclo // single helper aggregates many repository integration subtests
func TestRepository(
	t *testing.T,
	r goeventsource.Repository[uuid.UUID, *User],
	s goeventsource.Store[uuid.UUID],
) {
	t.Run("write_and_read_an_aggregate_with_a_single_event", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		name := testUserName
		email := testUserEmail

		u := Register(name, email)
		if err := r.Write(ctx, u); err != nil {
			t.Fatalf("user aggregate was not written: %s", err)
		}
		if u.Name != name {
			t.Errorf("user's name was not matched")
			t.Errorf("got: %#v", u.Name)
			t.Fatalf("want: %#v", name)
		}
		if u.Email != email {
			t.Errorf("user's email was not matched")
			t.Errorf("got: %#v", u.Email)
			t.Fatalf("want: %#v", email)
		}

		evs, err := s.Stream(ctx, goeventsource.RootID(u), goeventsource.StoreStreamNoFilter())
		if err != nil {
			t.Fatalf("events were not streamed")
		}
		goeventsourcetest.IdempotentEventsMatcher(
			t,
			evs,
			goeventsource.Events{
				NewUserWasRegisteredV1Event(func(e goeventsource.Event) goeventsource.Event {
					e.Version = 1
					e.DomainEvent = UserWasRegisteredV1{
						Name:  name,
						Email: email,
					}
					return e
				}),
			},
		)

		found, err := r.Read(ctx, goeventsource.RootID(u))
		if err != nil {
			t.Fatalf("user aggregate was not read: %s", err)
		}

		if !reflect.DeepEqual(u, found) {
			t.Error("aggregate was not matched")
			t.Errorf("got: %#v", found)
			t.Fatalf("want: %#v", u)
		}
	})

	t.Run("write_an_aggregate_with_a_thousands_of_concurrent_events", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		name := testUserName
		email := testUserEmail

		u := Register(name, email)
		if err := r.Write(ctx, u); err != nil {
			t.Fatalf("user aggregate was not written: %s", err)
		}
		if u.Name != name {
			t.Errorf("user's name was not matched")
			t.Errorf("got: %#v", u.Name)
			t.Fatalf("want: %#v", name)
		}
		if u.Email != email {
			t.Errorf("user's email was not matched")
			t.Errorf("got: %#v", u.Email)
			t.Fatalf("want: %#v", email)
		}
		if u.Confirmed {
			t.Fatalf("user was confirmed")
		}

		if err := u.Confirm(); err != nil {
			t.Fatalf("confiramtion was not succeed")
		}

		errCh := make(chan error, concurrentEmailRPCs)
		wg := sync.WaitGroup{}
		wg.Add(concurrentEmailRPCs)
		for i := range [concurrentEmailRPCs]int{} {
			go func(i int) {
				defer wg.Done()
				if err := u.ChangeEmail(fmt.Sprintf("email_%d@luke.com", i)); err != nil {
					errCh <- err
				}
			}(i)
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			t.Errorf("user's email was not changed: %s", err)
		}

		if err := r.Write(ctx, u); err != nil {
			t.Fatalf("user aggregate was not written: %s", err)
		}

		evs, err := s.Stream(ctx, goeventsource.RootID(u), goeventsource.StoreStreamNoFilter())
		if err != nil {
			t.Fatalf("events were not streamed: %s", err)
		}

		if len(evs) != expectedEventCountAfterConcurrent {
			t.Fatalf("ops!")
		}

		// we know only the order of the first and second event
		goeventsourcetest.IdempotentEventsMatcher(
			t,
			goeventsource.Events{evs[0], evs[1]},
			goeventsource.Events{
				NewUserWasRegisteredV1Event(func(e goeventsource.Event) goeventsource.Event {
					e.Version = 1
					e.DomainEvent = UserWasRegisteredV1{
						Name:  name,
						Email: email,
					}
					return e
				}),
				NewUserWasConfirmedV1Event(func(e goeventsource.Event) goeventsource.Event {
					e.Version = 2
					return e
				}),
			},
		)

		// we know only the order of the first and second event
		for i, ev := range evs[2:] {
			goeventsourcetest.IdempotentEventMatcher(
				t,
				ev,
				NewUserEmailWasChangedV1Event(func(e goeventsource.Event) goeventsource.Event {
					e.Version = goeventsource.Version(i + firstEmailChangeVersionOffset)
					e.DomainEvent = UserEmailWasChangedV1{
						Email: ev.DomainEvent.(UserEmailWasChangedV1).Email,
					}
					return e
				}),
			)
		}

		found, err := r.Read(ctx, goeventsource.RootID(u))
		if err != nil {
			t.Fatalf("user aggregate was not read: %s", err)
		}

		if !reflect.DeepEqual(u, found) {
			t.Error("aggregate was not matched")
			t.Errorf("got: %#v", found)
			t.Fatalf("want: %#v", u)
		}
	})

	t.Run("read_a_non_existing_root", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		found, err := r.Read(ctx, uuid.New())
		if !errors.Is(err, goeventsource.ErrRepositoryRead) {
			t.Fatalf("error was not matched: %s", err)
		}

		if found != nil {
			t.Fatalf("user aggregate was read: %v", found)
		}
	})

	t.Run("context_canceled", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		found, err := r.Read(ctx, uuid.New())
		if !errors.Is(err, goeventsource.ErrRepositoryRead) && !errors.Is(err, context.Canceled) {
			t.Fatalf("error was not matched: %s", err)
		}

		if found != nil {
			t.Fatalf("user aggregate was read: %v", found)
		}

		if err := r.Write(ctx, &User{}); !errors.Is(err, goeventsource.ErrRepositoryWrite) && !errors.Is(err, context.Canceled) {
			t.Fatalf("error was not matched: %s", err)
		}
	})
}

// TestRepositoryWithProjector tests a Repository that uses a Projector for read models.
// It verifies various scenarios related to read/write aggregates.
//
// The function expects a goeventsource.Repository implementation to be passed as a parameter for testing.
// It uses the provided repo to perform the necessary operations and validate the results.
func TestRepositoryWithProjector(
	t *testing.T,
	r goeventsource.Repository[uuid.UUID, *User],
	p *Projector,
	s goeventsource.Store[uuid.UUID],
) {
	t.Parallel()

	ctx := context.Background()
	name := testUserName
	email := testUserEmail

	u := Register(name, email)
	if err := r.Write(ctx, u); err != nil {
		t.Fatalf("user aggregate was not written: %s", err)
	}
	if u.Name != name {
		t.Errorf("user's name was not matched")
		t.Errorf("got: %#v", u.Name)
		t.Fatalf("want: %#v", name)
	}
	if u.Email != email {
		t.Errorf("user's email was not matched")
		t.Errorf("got: %#v", u.Email)
		t.Fatalf("want: %#v", email)
	}

	evs, err := s.Stream(ctx, goeventsource.RootID(u), goeventsource.StoreStreamNoFilter())
	if err != nil {
		t.Fatalf("events were not streamed")
	}
	goeventsourcetest.IdempotentEventsMatcher(
		t,
		evs,
		goeventsource.Events{
			NewUserWasRegisteredV1Event(func(e goeventsource.Event) goeventsource.Event {
				e.Version = 1
				e.DomainEvent = UserWasRegisteredV1{
					Name:  name,
					Email: email,
				}
				return e
			}),
		},
	)

	goeventsourcetest.IdempotentEventsMatcher(
		t,
		p.Events,
		goeventsource.Events{
			NewUserWasRegisteredV1Event(func(e goeventsource.Event) goeventsource.Event {
				e.Version = 1
				e.DomainEvent = UserWasRegisteredV1{
					Name:  name,
					Email: email,
				}
				return e
			}),
		},
	)
}
