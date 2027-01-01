// untested sections: 3

package gstruct

import (
	"fmt"
	"reflect"

	"github.com/onsi/gomega/format"
	"github.com/onsi/gomega/types"
)

// PointTo applies the given matcher to the value pointed to by actual. It fails if the pointer is
// nil.
//
//	actual := 5
//	Expect(&actual).To(PointTo(Equal(5)))
func PointTo(matcher types.GomegaMatcher) types.GomegaMatcher {
	return &PointerMatcher{
		Matcher: matcher,
	}
}

type PointerMatcher struct {
	Matcher types.GomegaMatcher

	// Failure message.
	failure string
}

func (m *PointerMatcher) Match(actual any) (bool, error) {
	// Stored on the way out: a progress report reads m.failure while m.Matcher runs, and wants the last message.
	failure := ""
	defer func() { m.failure = failure }()
	val := reflect.ValueOf(actual)

	// return error if actual type is not a pointer
	if val.Kind() != reflect.Ptr {
		err := fmt.Errorf("PointerMatcher expects a pointer but we have '%s'", val.Kind())
		failure = err.Error()
		return false, err
	}

	if !val.IsValid() || val.IsNil() {
		failure = format.Message(actual, "not to be <nil>")
		return false, nil
	}

	// Forward the value.
	elem := val.Elem().Interface()
	match, err := m.Matcher.Match(elem)
	if err != nil {
		failure = err.Error()
	} else if !match {
		failure = m.Matcher.FailureMessage(elem)
	}
	return match, err
}

func (m *PointerMatcher) FailureMessage(_ any) (message string) {
	return m.failure
}

func (m *PointerMatcher) NegatedFailureMessage(actual any) (message string) {
	if val := reflect.ValueOf(actual); val.Kind() == reflect.Ptr && !val.IsNil() {
		actual = val.Elem().Interface()
	}
	return m.Matcher.NegatedFailureMessage(actual)
}
