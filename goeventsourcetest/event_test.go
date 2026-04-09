package goeventsourcetest_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
	. "github.com/goeventsource/goeventsource/goeventsourcetest"
)

func TestWithIDOpt(t *testing.T) {
	iD := uuid.New()
	opt := WithIDOpt(iD)

	ev := goeventsource.Event{}
	ev = opt(ev)
	if !reflect.DeepEqual(ev.ID, iD) {
		t.Fatalf("expected %v, got %v", iD, ev.ID)
	}
}

func TestWithDomainEventOpt(t *testing.T) {
	domainEvent := DomainEventExampleOne{Name: uuid.NewString()}
	opt := WithDomainEventOpt(domainEvent)

	ev := goeventsource.Event{}
	ev = opt(ev)
	if !reflect.DeepEqual(ev.DomainEvent, domainEvent) {
		t.Fatalf("expected %v, got %v", domainEvent, ev.DomainEvent)
	}
}

func TestWithDomainEventNameOpt(t *testing.T) {
	domainEventName := goeventsource.DomainEventName(uuid.NewString())
	opt := WithDomainEventNameOpt(domainEventName)

	ev := goeventsource.Event{}
	ev = opt(ev)
	if ev.DomainEventName != domainEventName {
		t.Fatalf("expected %v, got %v", domainEventName, ev.DomainEventName)
	}
}

func TestWithVersionOpt(t *testing.T) {
	version := goeventsource.Version(29)
	opt := WithVersionOpt(version)

	ev := goeventsource.Event{}
	ev = opt(ev)
	if ev.Version != version {
		t.Fatalf("expected %v, got %v", version, ev.Version)
	}
}

func TestWithStreamIDOpt(t *testing.T) {
	streamID := uuid.New()
	opt := WithStreamIDOpt(streamID)

	ev := goeventsource.Event{}
	ev = opt(ev)
	if !reflect.DeepEqual(ev.StreamID, streamID) {
		t.Fatalf("expected %v, got %v", streamID, ev.StreamID)
	}
}

func TestWithStreamNameOpt(t *testing.T) {
	streamName := uuid.NewString()
	opt := WithStreamNameOpt(streamName)

	ev := goeventsource.Event{}
	ev = opt(ev)
	if ev.StreamName != streamName {
		t.Fatalf("expected %v, got %v", streamName, ev.StreamName)
	}
}

func TestWithOccurredAtOpt(t *testing.T) {
	occurredAt := time.Now()
	opt := WithOccurredAtOpt(occurredAt)

	ev := goeventsource.Event{}
	ev = opt(ev)
	if ev.OccurredAt != occurredAt {
		t.Fatalf("expected %v, got %v", occurredAt, ev.OccurredAt)
	}
}

func TestWithMetadataOpt(t *testing.T) {
	metadata := goeventsource.Metadata{"key": "value!"}
	opt := WithMetadataOpt(metadata)

	ev := goeventsource.Event{}
	ev = opt(ev)
	if !reflect.DeepEqual(ev.Metadata, metadata) {
		t.Fatalf("expected %v, got %v", metadata, ev.Metadata)
	}
}

func TestEventMatcher(t *testing.T) {
	t.Run("equal_events", func(t *testing.T) {
		matcher := &TestMatcher{TB: t}
		ev := newEventHelper(t)
		EventMatcher(matcher, ev, ev)
		matcher.MatchNoError()
	})

	t.Run("different_events", func(t *testing.T) {
		matcher := &TestMatcher{TB: t}

		first := goeventsource.Event{
			ID:              uuid.MustParse("9b440c87-65a3-4c6e-a36a-1e73577e4250"),
			DomainEvent:     DomainEventExampleOne{Name: uuid.MustParse("d199c11f-7dab-4e4b-ae9a-4c13de9cc8d2").String()},
			DomainEventName: (DomainEventExampleOne{}).DomainEventName(),
			Version:         101,
			StreamID:        uuid.MustParse("9e1c4b67-bc4f-4b4c-8f59-aa345e4c5e2b"),
			StreamName:      uuid.MustParse("72684a70-7750-4d57-a50b-293d8d82f396").String(),
			OccurredAt:      time.Date(2023, time.July, 18, 12, 11, 10, 9, time.UTC),
			Metadata:        goeventsource.Metadata{"key": "value", "another_key": "another_value"},
		}

		second := goeventsource.Event{
			ID:              uuid.MustParse("c6e84a6b-0c9d-46c5-9546-190d7a45d7f7"),
			DomainEvent:     DomainEventExampleTwo{Name: uuid.MustParse("8e22b979-28b4-4cda-912b-328d50e00a34").String()},
			DomainEventName: (DomainEventExampleTwo{}).DomainEventName(),
			Version:         202,
			StreamID:        uuid.MustParse("36be5d4e-4a7f-48e4-9d61-0988e3e1d95e"),
			StreamName:      uuid.MustParse("2c849cff-470c-4bfe-a77b-79bdfda3b8d2").String(),
			OccurredAt:      time.Date(2022, time.July, 18, 12, 11, 10, 9, time.UTC),
			Metadata:        goeventsource.Metadata{"value?": "key!"},
		}

		EventMatcher(matcher, first, second)

		errorMsgs := []string{
			"event property ID was not matched",
			"event property DomainEvent was not matched",
			"event property DomainEventName was not matched",
			"event property Version was not matched",
			"event property StreamID was not matched",
			"event property StreamName was not matched",
			"event property OccurredAt was not matched",
			"event property Metadata was not matched",
			"events were not matched",
			`got: goeventsource.Event{ID:uuid.UUID{0x9b, 0x44, 0xc, 0x87, 0x65, 0xa3, 0x4c, 0x6e, 0xa3, 0x6a, 0x1e, 0x73, 0x57, 0x7e, 0x42, 0x50}, DomainEvent:goeventsourcetest_test.DomainEventExampleOne{Name:"d199c11f-7dab-4e4b-ae9a-4c13de9cc8d2"}, DomainEventName:"domain_event_example_one", Version:0x65, StreamID:uuid.UUID{0x9e, 0x1c, 0x4b, 0x67, 0xbc, 0x4f, 0x4b, 0x4c, 0x8f, 0x59, 0xaa, 0x34, 0x5e, 0x4c, 0x5e, 0x2b}, StreamName:"72684a70-7750-4d57-a50b-293d8d82f396", OccurredAt:time.Date(2023, time.July, 18, 12, 11, 10, 9, time.UTC), Metadata:goeventsource.Metadata{"another_key":"another_value", "key":"value"}}`,
			`want: goeventsource.Event{ID:uuid.UUID{0xc6, 0xe8, 0x4a, 0x6b, 0xc, 0x9d, 0x46, 0xc5, 0x95, 0x46, 0x19, 0xd, 0x7a, 0x45, 0xd7, 0xf7}, DomainEvent:goeventsourcetest_test.DomainEventExampleTwo{Name:"8e22b979-28b4-4cda-912b-328d50e00a34"}, DomainEventName:"domain_event_example_two", Version:0xca, StreamID:uuid.UUID{0x36, 0xbe, 0x5d, 0x4e, 0x4a, 0x7f, 0x48, 0xe4, 0x9d, 0x61, 0x9, 0x88, 0xe3, 0xe1, 0xd9, 0x5e}, StreamName:"2c849cff-470c-4bfe-a77b-79bdfda3b8d2", OccurredAt:time.Date(2022, time.July, 18, 12, 11, 10, 9, time.UTC), Metadata:goeventsource.Metadata{"value?":"key!"}}`,
		}
		matcher.Match(errorMsgs)
	})
}

func TestEventsMatcher(t *testing.T) {
	t.Run("equal_events", func(t *testing.T) {
		matcher := &TestMatcher{TB: t}
		firstEvent := newEventHelper(t)
		secondEvent := newEventHelper(t)
		EventsMatcher(matcher, goeventsource.Events{firstEvent, secondEvent}, goeventsource.Events{firstEvent, secondEvent})
		matcher.MatchNoError()
	})

	t.Run("different_number_of_events", func(t *testing.T) {
		matcher := &TestMatcher{TB: t}

		firstEvent := newEventHelper(t)
		secondEvent := newEventHelper(t)
		EventsMatcher(matcher, goeventsource.Events{secondEvent}, goeventsource.Events{firstEvent, secondEvent})

		errorMsgs := []string{
			"streamed events length was not matched",
			"got: 1",
			"want: 2",
		}
		matcher.Match(errorMsgs)
	})
}

func TestIdempotentEventMatcher(t *testing.T) {
	t.Run("equal_events", func(t *testing.T) {
		matcher := &TestMatcher{TB: t}

		first := goeventsource.Event{
			ID:              uuid.New(),
			DomainEvent:     DomainEventExampleOne{Name: uuid.MustParse("8e22b979-28b4-4cda-912b-328d50e00a34").String()},
			DomainEventName: (DomainEventExampleOne{}).DomainEventName(),
			Version:         101,
			StreamID:        uuid.New(),
			StreamName:      uuid.MustParse("72684a70-7750-4d57-a50b-293d8d82f396").String(),
			OccurredAt:      time.Date(2023, time.July, 18, 12, 11, 10, 9, time.UTC),
			Metadata:        goeventsource.Metadata{"key": "value"},
		}

		second := goeventsource.Event{
			ID:              uuid.New(),
			DomainEvent:     DomainEventExampleOne{Name: uuid.MustParse("8e22b979-28b4-4cda-912b-328d50e00a34").String()},
			DomainEventName: (DomainEventExampleOne{}).DomainEventName(),
			Version:         101,
			StreamID:        uuid.New(),
			StreamName:      uuid.MustParse("72684a70-7750-4d57-a50b-293d8d82f396").String(),
			OccurredAt:      time.Date(2023, time.July, 18, 12, 11, 10, 9, time.UTC),
			Metadata:        goeventsource.Metadata{"key": "value"},
		}

		IdempotentEventMatcher(matcher, first, second)
		matcher.MatchNoError()
	})

	t.Run("different_events", func(t *testing.T) {
		matcher := &TestMatcher{TB: t}

		first := goeventsource.Event{
			ID:              uuid.MustParse("9b440c87-65a3-4c6e-a36a-1e73577e4250"),
			DomainEvent:     DomainEventExampleOne{Name: uuid.MustParse("d199c11f-7dab-4e4b-ae9a-4c13de9cc8d2").String()},
			DomainEventName: (DomainEventExampleOne{}).DomainEventName(),
			Version:         101,
			StreamID:        uuid.MustParse("9e1c4b67-bc4f-4b4c-8f59-aa345e4c5e2b"),
			StreamName:      uuid.MustParse("72684a70-7750-4d57-a50b-293d8d82f396").String(),
			OccurredAt:      time.Date(2023, time.July, 18, 12, 11, 10, 9, time.UTC),
			Metadata:        goeventsource.Metadata{"key": "value"},
		}

		second := goeventsource.Event{
			ID:              uuid.MustParse("c6e84a6b-0c9d-46c5-9546-190d7a45d7f7"),
			DomainEvent:     DomainEventExampleTwo{Name: uuid.MustParse("8e22b979-28b4-4cda-912b-328d50e00a34").String()},
			DomainEventName: (DomainEventExampleTwo{}).DomainEventName(),
			Version:         202,
			StreamID:        uuid.MustParse("36be5d4e-4a7f-48e4-9d61-0988e3e1d95e"),
			StreamName:      uuid.MustParse("2c849cff-470c-4bfe-a77b-79bdfda3b8d2").String(),
			OccurredAt:      time.Date(2022, time.July, 18, 12, 11, 10, 9, time.UTC),
			Metadata:        goeventsource.Metadata{"value?": "key!"},
		}

		IdempotentEventMatcher(matcher, first, second)

		errorMsgs := []string{
			"event property DomainEvent was not matched",
			"event property DomainEventName was not matched",
			"event property Version was not matched",
			"event property StreamName was not matched",
			"event property Metadata was not matched",
			"events were not matched",
			`got: goeventsource.Event{ID:uuid.UUID{0x9b, 0x44, 0xc, 0x87, 0x65, 0xa3, 0x4c, 0x6e, 0xa3, 0x6a, 0x1e, 0x73, 0x57, 0x7e, 0x42, 0x50}, DomainEvent:goeventsourcetest_test.DomainEventExampleOne{Name:"d199c11f-7dab-4e4b-ae9a-4c13de9cc8d2"}, DomainEventName:"domain_event_example_one", Version:0x65, StreamID:uuid.UUID{0x9e, 0x1c, 0x4b, 0x67, 0xbc, 0x4f, 0x4b, 0x4c, 0x8f, 0x59, 0xaa, 0x34, 0x5e, 0x4c, 0x5e, 0x2b}, StreamName:"72684a70-7750-4d57-a50b-293d8d82f396", OccurredAt:time.Date(2023, time.July, 18, 12, 11, 10, 9, time.UTC), Metadata:goeventsource.Metadata{"key":"value"}}`,
			`want: goeventsource.Event{ID:uuid.UUID{0xc6, 0xe8, 0x4a, 0x6b, 0xc, 0x9d, 0x46, 0xc5, 0x95, 0x46, 0x19, 0xd, 0x7a, 0x45, 0xd7, 0xf7}, DomainEvent:goeventsourcetest_test.DomainEventExampleTwo{Name:"8e22b979-28b4-4cda-912b-328d50e00a34"}, DomainEventName:"domain_event_example_two", Version:0xca, StreamID:uuid.UUID{0x36, 0xbe, 0x5d, 0x4e, 0x4a, 0x7f, 0x48, 0xe4, 0x9d, 0x61, 0x9, 0x88, 0xe3, 0xe1, 0xd9, 0x5e}, StreamName:"2c849cff-470c-4bfe-a77b-79bdfda3b8d2", OccurredAt:time.Date(2022, time.July, 18, 12, 11, 10, 9, time.UTC), Metadata:goeventsource.Metadata{"value?":"key!"}}`,
		}
		matcher.Match(errorMsgs)
	})
}

func TestIdempotentEventsMatcher(t *testing.T) {
	t.Run("equal_events", func(t *testing.T) {
		matcher := &TestMatcher{TB: t}
		firstEvent := newEventHelper(t)
		secondEvent := newEventHelper(t)
		EventsMatcher(matcher, goeventsource.Events{firstEvent, secondEvent}, goeventsource.Events{firstEvent, secondEvent})
		matcher.MatchNoError()
	})

	t.Run("different_number_of_events", func(t *testing.T) {
		matcher := &TestMatcher{TB: t}

		firstEvent := newEventHelper(t)
		secondEvent := newEventHelper(t)
		IdempotentEventsMatcher(matcher, goeventsource.Events{secondEvent}, goeventsource.Events{firstEvent, secondEvent})

		errorMsgs := []string{
			"streamed events length was not matched",
			"got: 1",
			"want: 2",
		}
		matcher.Match(errorMsgs)
	})
}

func newEventHelper(t *testing.T) goeventsource.Event {
	t.Helper()

	return goeventsource.Event{
		ID:              uuid.New(),
		DomainEvent:     DomainEventExampleOne{Name: uuid.NewString()},
		DomainEventName: (DomainEventExampleOne{}).DomainEventName(),
		Version:         101,
		StreamID:        uuid.New(),
		StreamName:      uuid.NewString(),
		OccurredAt:      time.Now(),
		Metadata:        goeventsource.Metadata{"key": "value"},
	}
}
