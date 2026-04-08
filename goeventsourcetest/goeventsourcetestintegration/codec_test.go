package goeventsourcetestintegration_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
	. "github.com/goeventsource/goeventsource/goeventsourcetest/goeventsourcetestintegration"
)

func TestNewJSONEncodeDecoder(t *testing.T) {
	tests := map[string]struct {
		event       goeventsource.Event
		domainEvent goeventsource.DomainEvent
		want        []byte
	}{
		"user_was_registered_v1": {
			event:       NewUserWasRegisteredV1Event(),
			domainEvent: UserWasRegisteredV1{},
			want:        []byte("{\"Name\":\"Luke\",\"Email\":\"hi@luke.com\"}\n"),
		},
		"user_was_confirmed_v1": {
			event:       NewUserWasConfirmedV1Event(),
			domainEvent: UserWasConfirmedV1{},
			want:        []byte("{}\n"),
		},
		"user_email_was_changed_v1": {
			event:       NewUserEmailWasChangedV1Event(),
			domainEvent: UserEmailWasChangedV1{},
			want:        []byte("{\"Email\":\"hi@newluke.com\"}\n"),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			encDec := NewJSONEncodeDecoder()
			got, err := encDec.Encode(test.event)
			if err != nil {
				t.Fatalf("encode was failed: %s", err)
			}

			if !bytes.Equal(got, test.want) {
				t.Error("encoded event was mismatched")
				t.Errorf("got: %s", got)
				t.Fatalf("want: %s", test.want)
			}

			var ev goeventsource.Event
			ev.DomainEventName = test.event.DomainEventName
			if err := encDec.Decode(got, &ev); err != nil {
				t.Fatalf("decode was failed: %s", err)
			}

			if ev.DomainEvent != test.event.DomainEvent {
				t.Fatalf("domain event mismatched: %s", err)
			}
		})
	}
}

func TestNewJSONRootEncodeDecoder(t *testing.T) {
	encdec := goeventsource.JSONRootEncodeDecoder[uuid.UUID, *User]{
		FactoryFunc: func(k uuid.UUID, version goeventsource.Version) *User {
			return &User{
				BaseRoot: goeventsource.NewBase(k, UserAggregateName, version),
			}
		},
	}
	name := "Luke"
	email := "hi@luke.com"

	u := Register(name, email)

	goeventsource.FlushEvents(u)
	data, err := encdec.Encode(u)
	if err != nil {
		panic(err)
	}

	t.Logf("%v", data)

	u2 := &User{}
	if err := encdec.Decode(data, &u2); err != nil {
		panic(err)
	}

	if !reflect.DeepEqual(u, u2) {
		t.Error("decoded root was mismatched")
		t.Errorf("got: %v", u2)
		t.Fatalf("want: %v", u)
	}
}
