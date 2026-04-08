package goeventsourcetestintegration

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
)

// TestSnapshotterWithAlwaysStrategy is a helper function for testing the behavior of a goeventsource.Snapshotter.
// It verifies various scenarios related to read/write snapshots when it should *always* write snapshots.
//
// The function expects a goeventsource.Snapshotter implementation to be passed as a parameter for testing.
// It uses the provided snapshotter to perform the necessary operations and validate the results.
func TestSnapshotterWithAlwaysStrategy(t *testing.T, snap goeventsource.Snapshotter[uuid.UUID, *User]) {
	t.Run("write_and_read", func(t *testing.T) {
		ctx := context.Background()

		name := "Luke"
		email := "hi@luke.com"

		u := Register(name, email)
		if err := snap.WriteSnapshot(ctx, u); err != nil {
			t.Fatalf("snapshot was not written: %s", err)
		}

		found, err := snap.ReadSnapshot(ctx, goeventsource.RootID(u))
		if err != nil {
			t.Fatalf("snapshot was not read: %s", err)
		}

		if found.Name != name {
			t.Error("name was not matched")
			t.Errorf("got: %s", found.Name)
			t.Fatalf("want: %s", name)
		}

		if found.Email != email {
			t.Error("email was not matched")
			t.Errorf("got: %s", found.Email)
			t.Fatalf("want: %s", email)
		}
	})

	testSnapshotterCommon(t, snap)
}

// TestSnapshotterWithNeverStrategy is a helper function for testing the behavior of a goeventsource.Snapshotter.
// It verifies various scenarios related to read/write snapshots when it should *never* write snapshots.
//
// The function expects a goeventsource.Snapshotter implementation to be passed as a parameter for testing.
// It uses the provided snapshotter to perform the necessary operations and validate the results.
func TestSnapshotterWithNeverStrategy(t *testing.T, snap goeventsource.Snapshotter[uuid.UUID, *User]) {
	t.Run("write_and_read", func(t *testing.T) {
		ctx := context.Background()

		name := "Luke"
		email := "hi@luke.com"

		u := Register(name, email)
		if err := snap.WriteSnapshot(ctx, u); err != nil {
			t.Fatalf("snapshot was not written: %s", err)
		}

		found, err := snap.ReadSnapshot(ctx, goeventsource.RootID(u))
		if !errors.Is(err, goeventsource.ErrSnapshotterReadNotFound) {
			t.Fatalf("read snapshot error was not matched: %s", err)
		}

		if found != nil {
			t.Fatalf("user aggregate was returned: %s", err)
		}
	})

	testSnapshotterCommon(t, snap)
}

func testSnapshotterCommon(t *testing.T, snap goeventsource.Snapshotter[uuid.UUID, *User]) {
	t.Run("read_not_found", func(t *testing.T) {
		ctx := context.Background()

		found, err := snap.ReadSnapshot(ctx, uuid.New())
		if !errors.Is(err, goeventsource.ErrSnapshotterReadNotFound) {
			t.Fatalf("read snapshot error was not matched: %s", err)
		}

		if found != nil {
			t.Fatalf("user aggregate was returned: %s", err)
		}
	})

	t.Run("context_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		u := Register("", "")
		if err := snap.WriteSnapshot(ctx, u); !errors.Is(err, goeventsource.ErrSnapshotterWrite) && !errors.Is(err, context.Canceled) {
			t.Fatalf("write snapshot error: %s", err)
		}

		found, readErr := snap.ReadSnapshot(ctx, goeventsource.RootID(u))
		if !errors.Is(readErr, goeventsource.ErrSnapshotterRead) && !errors.Is(readErr, context.Canceled) {
			t.Fatalf("read snapshot error was not matched: got %v", readErr)
		}

		if found != nil {
			t.Fatalf("user aggregate was returned: %#v", found)
		}
	})
}
