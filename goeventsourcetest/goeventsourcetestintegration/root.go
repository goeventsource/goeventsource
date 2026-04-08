package goeventsourcetestintegration

import (
	"errors"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
)

// UserAggregateName is the name of the user aggregate.
const UserAggregateName = "user_aggregate"

var (
	ErrUserConfirmed = errors.New("could not confirm an already confirmed user")
)

// User represents an aggregate Root for user-related operations.
type User struct {
	*goeventsource.BaseRoot[uuid.UUID]
	Name      string
	Email     string
	Confirmed bool
}

// Register creates a new User and records a UserWasRegisteredV1 event to initialize it.
// It returns the created User or an error if the event recording fails.
func Register(name, email string) *User {
	u := &User{
		BaseRoot: goeventsource.NewBase(uuid.New(), UserAggregateName, 0),
	}

	goeventsource.Record(u, UserWasRegisteredV1{
		Name:  name,
		Email: email,
	})

	return u
}

func (u *User) Confirm() error {
	if u.Confirmed {
		return ErrUserConfirmed
	}

	goeventsource.Record(u, UserWasConfirmedV1{})
	return nil
}

func (u *User) ChangeEmail(email string) error {
	goeventsource.Record(u, UserEmailWasChangedV1{Email: email})

	return nil
}

// Apply applies a domain event to the User aggregate, modifying its internal state.
// It implements the Apply function of the goeventsource.Root interface.
func (u *User) Apply(e goeventsource.DomainEvent) {
	switch t := e.(type) {

	case UserWasRegisteredV1:
		u.Name = t.Name
		u.Email = t.Email

	case UserWasConfirmedV1:
		u.Confirmed = true

	case UserEmailWasChangedV1:
		u.Email = t.Email

	}
}
