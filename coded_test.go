package goeventsource_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/google/uuid"

	. "github.com/goeventsource/goeventsource"
	"github.com/goeventsource/goeventsource/goeventsourcetest"
	"github.com/goeventsource/goeventsource/goeventsourcetest/goeventsourcetestintegration"
)

func TestJSONRootEncodeDecoder_Decode(t *testing.T) {
	codec := NewJSONRootEncodeDecoder(
		func(id uuid.UUID, v Version) *BaseRoot[uuid.UUID] {
			return NewBase(id, Name(t.Name()), v)
		},
	)

	snapshot := []byte(`{"id":"f3b64293-feeb-465c-a26f-a9af54ddfdd8","version":101,"State":{}}`)
	root := &BaseRoot[uuid.UUID]{}
	if err := codec.Decode(snapshot, &root); err != nil {
		t.Fatalf("root was not decoded: %s", err)
	}

	if want := "f3b64293-feeb-465c-a26f-a9af54ddfdd8"; RootID(root).String() != want {
		t.Error("decoded root id was not matched")
		t.Errorf("got: %s", RootID(root))
		t.Fatalf("want: %s", want)
	}
	if want := t.Name(); RootName(root).String() != want {
		t.Error("decoded root rootName was not matched")
		t.Errorf("got: %s", RootName(root))
		t.Fatalf("want: %s", want)
	}

	if want := Version(101); RootVersion(root) != want {
		t.Error("decoded root rootVersion was not matched")
		t.Errorf("got: %d", RootVersion(root))
		t.Fatalf("want: %d", want)
	}
}

func TestJSONRootEncodeDecoder_RoundTrip_nonEmptyState(t *testing.T) {
	id := uuid.MustParse("a1b64293-feeb-465c-a26f-a9af54ddfdd1")
	codec := NewJSONRootEncodeDecoder(
		func(uid uuid.UUID, v Version) *goeventsourcetestintegration.User {
			return &goeventsourcetestintegration.User{
				BaseRoot: NewBase(uid, Name(goeventsourcetestintegration.UserAggregateName), v),
			}
		},
	)
	u := &goeventsourcetestintegration.User{
		BaseRoot: NewBase(id, Name(goeventsourcetestintegration.UserAggregateName), 7),
		Name:     "Ada",
		Email:    "ada@example.com",
	}
	b, err := codec.Encode(u)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var got *goeventsourcetestintegration.User
	if err := codec.Decode(b, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Name != u.Name || got.Email != u.Email {
		t.Fatalf("state fields: got Name=%q Email=%q want Name=%q Email=%q", got.Name, got.Email, u.Name, u.Email)
	}
	if RootVersion(got) != RootVersion(u) {
		t.Fatalf("version: got %d want %d", RootVersion(got), RootVersion(u))
	}
}

func TestJSONRootEncodeDecoder_Encode(t *testing.T) {
	codec := NewJSONRootEncodeDecoder(
		func(id uuid.UUID, v Version) *BaseRoot[uuid.UUID] {
			return NewBase(id, Name(t.Name()), v)
		},
	)
	root := NewBase(uuid.MustParse("a3b64293-feeb-465c-a26f-a9af54ddfdd7"), Name(t.Name()), 6)
	got, err := codec.Encode(root)
	if err != nil {
		t.Fatalf("root was not encoded: %s", err)
	}

	want := []byte("{\"ID\":\"a3b64293-feeb-465c-a26f-a9af54ddfdd7\",\"Version\":6,\"State\":{}}\n")
	if !bytes.Equal(got, want) {
		t.Error("decoded root was not matched")
		t.Errorf("got: %s", got)
		t.Fatalf("want: %s", want)
	}
}

func TestDomainEventEncodeDecoderWrapper_Decode(t *testing.T) {
	firstDomainEv := goeventsourcetest.NewGenericDomainEvent(
		goeventsourcetest.WithNameOpt("first"),
		goeventsourcetest.WithDataOpt(map[string]string{"first_key": "first_val"}),
	)
	secondDomainEv := goeventsourcetest.NewGenericDomainEvent(
		goeventsourcetest.WithNameOpt("second"),
		goeventsourcetest.WithDataOpt(map[string]string{"second_key": "second_val"}),
	)

	codec := NewDomainEventEncodeDecoderWrapper(map[DomainEventName]DomainEventEncodeDecoder{
		firstDomainEv.DomainEventName():  NewJSONDomainEventEncodeDecoder[goeventsourcetest.GenericDomainEvent](),
		secondDomainEv.DomainEventName(): NewJSONDomainEventEncodeDecoder[goeventsourcetest.GenericDomainEvent](),
	})

	tests := map[string]struct {
		data  []byte
		event Event
		want  DomainEvent
	}{
		"first": {
			data: []byte("{\"Name\":\"first\",\"Data\":{\"first_key\":\"first_val\"}}\n"),
			event: goeventsourcetest.NewEvent(
				goeventsourcetest.WithDomainEventNameOpt(firstDomainEv.Name),
			),
			want: firstDomainEv,
		},
		"second": {
			data: []byte("{\"Name\":\"second\",\"Data\":{\"second_key\":\"second_val\"}}\n"),
			event: goeventsourcetest.NewEvent(
				goeventsourcetest.WithDomainEventNameOpt(secondDomainEv.Name),
			),
			want: secondDomainEv,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ev := test.event
			if err := codec.Decode(test.data, &ev); err != nil {
				t.Fatalf("domain event was not decoded: %s", err)
			}

			if !reflect.DeepEqual(ev.DomainEvent, test.want) {
				t.Error("decoded event was not matched")
				t.Errorf("got: %v", ev.DomainEvent)
				t.Fatalf("want: %v", test.want)
			}
		})
	}
}

func TestDomainEventEncodeDecoderWrapper_Encode(t *testing.T) {
	firstDomainEv := goeventsourcetest.NewGenericDomainEvent(
		goeventsourcetest.WithNameOpt("first"),
		goeventsourcetest.WithDataOpt(map[string]string{"first_key": "first_val"}),
	)
	secondDomainEv := goeventsourcetest.NewGenericDomainEvent(
		goeventsourcetest.WithNameOpt("second"),
		goeventsourcetest.WithDataOpt(map[string]string{"second_key": "second_val"}),
	)

	codec := NewDomainEventEncodeDecoderWrapper(map[DomainEventName]DomainEventEncodeDecoder{
		firstDomainEv.DomainEventName():  NewJSONDomainEventEncodeDecoder[goeventsourcetest.GenericDomainEvent](),
		secondDomainEv.DomainEventName(): NewJSONDomainEventEncodeDecoder[goeventsourcetest.GenericDomainEvent](),
	})

	tests := map[string]struct {
		ev   Event
		want []byte
	}{
		"first": {
			ev: goeventsourcetest.NewEvent(
				goeventsourcetest.WithDomainEventNameOpt(firstDomainEv.Name),
				goeventsourcetest.WithDomainEventOpt(firstDomainEv),
			),
			want: []byte("{\"Name\":\"first\",\"Data\":{\"first_key\":\"first_val\"}}\n"),
		},
		"second": {
			ev: goeventsourcetest.NewEvent(
				goeventsourcetest.WithDomainEventNameOpt(secondDomainEv.Name),
				goeventsourcetest.WithDomainEventOpt(secondDomainEv),
			),
			want: []byte("{\"Name\":\"second\",\"Data\":{\"second_key\":\"second_val\"}}\n"),
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := codec.Encode(test.ev)
			if err != nil {
				t.Fatalf("domain event was not encoded: %s", err)
			}

			if !bytes.Equal(got, test.want) {
				t.Error("encoded domain event was not matched")
				t.Errorf("got: %s", got)
				t.Fatalf("want: %s", test.want)
			}
		})
	}
}

func TestJSONDomainEventEncodeDecoder_Decode(t *testing.T) {
	codec := NewJSONDomainEventEncodeDecoder[goeventsourcetest.GenericDomainEvent]()

	ev := goeventsourcetest.NewEvent()
	got := []byte("{\"Name\":\"TestJSONDomainEventEncodeDecoder_Decode\",\"Data\":{\"key\":\"val\"}}\n")
	if err := codec.Decode(got, &ev); err != nil {
		t.Fatalf("domain event was not encoded: %s", err)
	}

	n := DomainEventName(t.Name())
	data := map[string]string{"key": "val"}

	want := goeventsourcetest.NewGenericDomainEvent(
		goeventsourcetest.WithNameOpt(n),
		goeventsourcetest.WithDataOpt(data),
	)
	if got := ev.DomainEvent.(goeventsourcetest.GenericDomainEvent); !reflect.DeepEqual(got, want) {
		t.Error("decoded domain event was not matched")
		t.Errorf("got: %s", got)
		t.Fatalf("want: %s", want)
	}
}

func TestJSONDomainEventEncodeDecoder_Encode(t *testing.T) {
	n := DomainEventName(t.Name())
	data := map[string]string{"key": "val"}

	domainEV := goeventsourcetest.NewGenericDomainEvent(
		goeventsourcetest.WithNameOpt(n),
		goeventsourcetest.WithDataOpt(data),
	)
	ev := goeventsourcetest.NewEvent(goeventsourcetest.WithDomainEventOpt(domainEV))
	codec := NewJSONDomainEventEncodeDecoder[goeventsourcetest.GenericDomainEvent]()

	got, err := codec.Encode(ev)
	if err != nil {
		t.Fatalf("domain event was not encoded: %s", err)
	}

	want := []byte("{\"Name\":\"TestJSONDomainEventEncodeDecoder_Encode\",\"Data\":{\"key\":\"val\"}}\n")
	if !bytes.Equal(got, want) {
		t.Error("encoded domain event was not matched")
		t.Errorf("got: %s", got)
		t.Fatalf("want: %s", want)
	}
}
