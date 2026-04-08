package goeventsourcetest_test

import (
	"github.com/goeventsource/goeventsource"
)

type DomainEventExampleOne struct {
	Name string
}

func (d DomainEventExampleOne) DomainEventName() goeventsource.DomainEventName {
	return "domain_event_example_one"
}

type DomainEventExampleTwo struct {
	Name string
}

func (d DomainEventExampleTwo) DomainEventName() goeventsource.DomainEventName {
	return "domain_event_example_two"
}
