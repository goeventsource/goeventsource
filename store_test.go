package goeventsource_test

import (
	"testing"

	. "github.com/goeventsource/goeventsource"
)

func TestStoreStreamNoFilter(t *testing.T) {
	f := StoreStreamNoFilter()
	if f.From != 0 {
		t.Fatalf("could not match default filter: %d", f.From)
	}
}
