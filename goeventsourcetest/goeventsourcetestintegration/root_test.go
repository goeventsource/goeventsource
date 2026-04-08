package goeventsourcetestintegration_test

import (
	"errors"
	"testing"

	"github.com/goeventsource/goeventsource"
	. "github.com/goeventsource/goeventsource/goeventsourcetest/goeventsourcetestintegration"
)

func TestUser(t *testing.T) {
	name := "luke"
	email := "hi@luke.com"

	u := Register(name, email)

	if u.Name != name {
		t.Error("user name was not matched")
		t.Errorf("got: %s", u.Name)
		t.Fatalf("want: %s", name)
	}

	if u.Email != email {
		t.Error("user email was not matched")
		t.Errorf("got: %s", u.Email)
		t.Fatalf("want: %s", email)
	}

	if u.Confirmed {
		t.Fatal("user was marked as confirmed")
	}

	if err := u.Confirm(); err != nil {
		t.Fatalf("user was confirmed: %s", err)
	}
	if !u.Confirmed {
		t.Fatal("user was not marked as confirmed")
	}

	if err := u.Confirm(); !errors.Is(err, ErrUserConfirmed) {
		t.Fatalf("user was confirmed twice")
	}

	newEmail := "hi-again@luke.com"
	if err := u.ChangeEmail(newEmail); err != nil {
		t.Fatalf("user email was not changes")
	}

	if u.Email != newEmail {
		t.Error("user email was not matched")
		t.Errorf("got: %s", u.Email)
		t.Fatalf("want: %s", newEmail)
	}

	events := goeventsource.PeekEvents(u)
	if len(events) != 3 {
		t.Fatalf("user has more than 3 events: %d", len(events))
	}
}
