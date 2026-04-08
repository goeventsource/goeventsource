package goeventsource_test

import (
	"testing"

	. "github.com/goeventsource/goeventsource"
)

func TestSnapshotterWriteAlways(t *testing.T) {
	res := SnapshotterWriteStrategyAlways[ID, *BaseRoot[ID]]()(nil)
	if !res {
		t.Fatalf("result was not matched: %t", res)
	}
}

func TestSnapshotterWriteByVersionStep(t *testing.T) {
	strategy := SnapshotterWriteStrategyByVersionStep[ID, *BaseRoot[ID]](2)
	if res := strategy(NewBase[ID](nil, "", 1)); res {
		t.Fatalf("result was not matched: %t", res)
	}
	if res := strategy(NewBase[ID](nil, "", 2)); !res {
		t.Fatalf("result was not matched: %t", res)
	}
}

func TestSnapshotterWriteNever(t *testing.T) {
	res := SnapshotterWriteStrategyNever[ID, *BaseRoot[ID]]()(nil)
	if res {
		t.Fatalf("result was not matched: %t", res)
	}
}
