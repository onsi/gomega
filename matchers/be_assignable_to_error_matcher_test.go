package matchers_test

import (
	"errors"
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/matchers"
)

type notFoundErr struct {
	Name string
}

func (e *notFoundErr) Error() string { return e.Name + " not found" }

type timeoutErr struct{}

func (timeoutErr) Error() string { return "timed out" }
func (timeoutErr) Timeout() bool { return true }

type valueErr struct{ Code int }

func (valueErr) Error() string { return "value error" }

var _ = Describe("BeAssignableToErrorMatcher", func() {
	var notFound *notFoundErr

	BeforeEach(func() {
		notFound = nil
	})

	When("actual is, or wraps, an assignable error", func() {
		It("succeeds on a direct match and assigns the target", func() {
			original := &notFoundErr{Name: "config.yaml"}

			Expect(original).To(BeAssignableToError(&notFound))
			Expect(notFound).To(BeIdenticalTo(original))
		})

		It("succeeds through fmt.Errorf %w wrapping", func() {
			original := &notFoundErr{Name: "config.yaml"}
			err := fmt.Errorf("loading config: %w", fmt.Errorf("reading: %w", original))

			Expect(err).To(BeAssignableToError(&notFound))
			Expect(notFound).To(BeIdenticalTo(original))
		})

		It("succeeds through errors.Join", func() {
			original := &notFoundErr{Name: "config.yaml"}
			err := errors.Join(errors.New("first"), fmt.Errorf("second: %w", original))

			Expect(err).To(BeAssignableToError(&notFound))
			Expect(notFound).To(BeIdenticalTo(original))
		})

		It("succeeds for a value-typed error", func() {
			var target valueErr

			Expect(fmt.Errorf("wrapped: %w", valueErr{Code: 7})).To(BeAssignableToError(&target))
			Expect(target.Code).To(Equal(7))
		})

		It("succeeds for an interface target and assigns the target", func() {
			var target interface{ Timeout() bool }
			err := fmt.Errorf("calling service: %w", timeoutErr{})

			Expect(err).To(BeAssignableToError(&target))
			Expect(target).NotTo(BeNil())
			Expect(target.Timeout()).To(BeTrue())
		})
	})

	When("no error in the chain is assignable", func() {
		It("does not succeed and leaves the target untouched", func() {
			err := fmt.Errorf("loading config: %w", errors.New("permission denied"))

			Expect(err).NotTo(BeAssignableToError(&notFound))
			Expect(notFound).To(BeNil())
		})

		It("does not succeed for an interface the chain does not implement", func() {
			var target interface{ Timeout() bool }

			Expect(errors.New("plain")).NotTo(BeAssignableToError(&target))
			Expect(target).To(BeNil())
		})

		It("shows the failure message", func() {
			err := fmt.Errorf("loading config: %w", errors.New("permission denied"))

			failures := InterceptGomegaFailures(func() {
				Expect(err).To(BeAssignableToError(&notFound))
			})

			Expect(failures).To(HaveLen(1))
			Expect(failures[0]).To(MatchRegexp(`^Expected\n    <\*fmt\.wrapError \| 0x[0-9a-f]+>: \n?\s*loading config: permission denied`))
			Expect(failures[0]).To(HaveSuffix("\nto have an error in its chain assignable to *matchers_test.notFoundErr"))
		})
	})

	It("shows the negated failure message", func() {
		err := fmt.Errorf("loading config: %w", &notFoundErr{Name: "config.yaml"})

		failures := InterceptGomegaFailures(func() {
			Expect(err).NotTo(BeAssignableToError(&notFound))
		})

		Expect(failures).To(HaveLen(1))
		Expect(failures[0]).To(HaveSuffix("\nnot to have an error in its chain assignable to *matchers_test.notFoundErr"))
	})

	When("actual is nil", func() {
		It("returns an error", func() {
			success, err := (&BeAssignableToErrorMatcher{Target: &notFound}).Match(nil)

			Expect(success).To(BeFalse())
			Expect(err).To(MatchError("Expected an error, got nil"))
		})

		It("returns an error for a nil error interface value", func() {
			var nilErr error

			success, err := (&BeAssignableToErrorMatcher{Target: &notFound}).Match(nilErr)

			Expect(success).To(BeFalse())
			Expect(err).To(MatchError("Expected an error, got nil"))
		})
	})

	When("actual is not an error", func() {
		It("returns an error", func() {
			success, err := (&BeAssignableToErrorMatcher{Target: &notFound}).Match("not an error")

			Expect(success).To(BeFalse())
			Expect(err).To(MatchError(ContainSubstring("Expected an error.  Got:\n    <string>: not an error")))
		})
	})

	Describe("a target errors.As would panic on", func() {
		var typedNil *notFoundErr
		var nilTargetPointer **notFoundErr
		var notAnError struct{ Name string }
		var nonErrorPointer *struct{ Name string }

		DescribeTable("returns an error instead of panicking",
			func(target any, description string) {
				matcher := &BeAssignableToErrorMatcher{Target: target}
				actual := fmt.Errorf("wrapped: %w", &notFoundErr{Name: "x"})

				var success bool
				var err error
				Expect(func() { success, err = matcher.Match(actual) }).NotTo(Panic())

				Expect(success).To(BeFalse())
				Expect(err).To(MatchError(ContainSubstring("BeAssignableToError expects a non-nil pointer to a type implementing error or to an interface, got:\n    " + description)))
			},
			Entry("an untyped nil", nil, "<nil>: nil"),
			Entry("a non-pointer", notFoundErr{}, "<matchers_test.notFoundErr>"),
			Entry("a pointer to a non-error type", &notAnError, "<*struct { Name string }"),
			Entry("a pointer to a pointer to a non-error type", &nonErrorPointer, "<**struct { Name string }"),
			Entry("a nil typed pointer", nilTargetPointer, "<**matchers_test.notFoundErr | 0x0>: nil"),
			Entry("a pointer to a type that only its pointer implements error", &notFoundErr{}, "<*matchers_test.notFoundErr"),
			Entry("an error value rather than a pointer to one", typedNil, "<*matchers_test.notFoundErr | 0x0>: nil"),
		)

		It("reports the bad target even when actual is nil", func() {
			_, err := (&BeAssignableToErrorMatcher{Target: nil}).Match(nil)

			Expect(err).To(MatchError(ContainSubstring("BeAssignableToError expects a non-nil pointer")))
		})

		It("fails the assertion with the bad target message", func() {
			failures := InterceptGomegaFailures(func() {
				Expect(errors.New("boom")).To(BeAssignableToError(notFoundErr{}))
			})

			Expect(failures).To(HaveLen(1))
			Expect(failures[0]).To(ContainSubstring("BeAssignableToError expects a non-nil pointer to a type implementing error or to an interface"))
		})

		It("does not panic when formatting failure messages for an invalid target", func() {
			actual := errors.New("boom")

			for _, tc := range []struct {
				target any
				want   string
			}{
				{target: nil, want: "<nil>"},
				{target: notFoundErr{}, want: "matchers_test.notFoundErr"},
			} {
				matcher := &BeAssignableToErrorMatcher{Target: tc.target}

				Expect(func() {
					Expect(matcher.FailureMessage(actual)).To(ContainSubstring(tc.want))
					Expect(matcher.NegatedFailureMessage(actual)).To(ContainSubstring(tc.want))
				}).NotTo(Panic())
			}
		})
	})
})
