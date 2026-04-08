package goeventsourcetest_test

import (
	"fmt"
	"reflect"
	"testing"
)

// TestMatcher is a struct that embeds testing.TB
// It is used to test the testing helpers provided by this package.
type TestMatcher struct {
	testing.TB
	errorMsgs []string
	failed    bool
}

func (t *TestMatcher) Error(args ...any) {
	t.fail()

	var strArgs []string
	for i := range args {
		strArgs = append(strArgs, fmt.Sprintf("%v", args[i]))
	}
	t.errorMsgs = append(t.errorMsgs, strArgs...)
}

func (t *TestMatcher) Errorf(format string, args ...any) {
	t.fail()

	msg := fmt.Sprintf(format, args...)
	t.errorMsgs = append(t.errorMsgs, msg)
}

func (t *TestMatcher) fail() {
	t.failed = true
}

func (t *TestMatcher) Failed() bool {
	return t.failed
}

// MatchNoError fails if an `error` or `fatal` call were executed
func (t *TestMatcher) MatchNoError() {
	t.match(nil, false)
}

// Match matches all the error messages as well as the fatal message are the expected one
func (t *TestMatcher) Match(errorMsgs []string) {
	t.match(errorMsgs, true)
}

func (t *TestMatcher) match(errorMsgs []string, failed bool) {
	if !reflect.DeepEqual(errorMsgs, t.errorMsgs) {
		t.TB.Error("error messages were not matched")
		t.TB.Errorf("got: %s", t.errorMsgs)
		t.TB.Fatalf("want: %s", errorMsgs)
	}

	if failed != t.failed {
		t.TB.Error("failed was not matched")
		t.TB.Errorf("got: %t", t.failed)
		t.TB.Fatalf("want: %t", failed)
	}
}
