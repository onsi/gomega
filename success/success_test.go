package success_test

import (
	"errors"
	"runtime"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/ginkgo/v2/types"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/success"
)

type widget struct {
	Name  string
	Sizes []int
}

type failure struct {
	message  string
	location types.CodeLocation
}

// captureFailures runs f with a fail handler that records each failure and its location, as Ginkgo's does, and returns
// instead of panicking.  The suite's handler is back before it returns so assertions on the result report normally.
func captureFailures(f func()) []failure {
	var failures []failure
	RegisterFailHandler(func(message string, callerSkip ...int) {
		skip := 0
		if len(callerSkip) > 0 {
			skip = callerSkip[0]
		}
		failures = append(failures, failure{message: message, location: types.NewCodeLocation(skip + 1)})
	})
	defer RegisterFailHandler(Fail)
	f()
	return failures
}

var _ = Describe("Successfully", func() {
	boom := errors.New("boom")

	Context("when the error is nil", func() {
		It("returns an int", func() {
			var got int
			failures := captureFailures(func() { got = Successfully(42, nil) })
			Expect(failures).To(BeEmpty())
			Expect(got).To(Equal(42))
		})

		It("returns a string", func() {
			var got string
			failures := captureFailures(func() { got = Successfully("foo", nil) })
			Expect(failures).To(BeEmpty())
			Expect(got).To(Equal("foo"))
		})

		It("returns a struct", func() {
			var got widget
			failures := captureFailures(func() { got = Successfully(widget{Name: "sprocket", Sizes: []int{1, 2}}, nil) })
			Expect(failures).To(BeEmpty())
			Expect(got).To(Equal(widget{Name: "sprocket", Sizes: []int{1, 2}}))
		})

		It("returns the very same pointer", func() {
			w := &widget{Name: "sprocket"}
			var got *widget
			failures := captureFailures(func() { got = Successfully(w, nil) })
			Expect(failures).To(BeEmpty())
			Expect(got).To(BeIdenticalTo(w))
		})

		It("returns a nil pointer and a zero value without complaint", func() {
			var gotPtr *widget
			var gotInt int
			failures := captureFailures(func() {
				gotPtr = Successfully((*widget)(nil), nil)
				gotInt = Successfully(0, nil)
			})
			Expect(failures).To(BeEmpty())
			Expect(gotPtr).To(BeNil())
			Expect(gotInt).To(BeZero())
		})

		It("unwraps the pair a function returns", func() {
			parse := func() (int, error) { return 7, nil }
			var got int
			failures := captureFailures(func() { got = Successfully(parse()) })
			Expect(failures).To(BeEmpty())
			Expect(got).To(Equal(7))
		})
	})

	Context("when the error is non-nil", func() {
		It("fails once, with the error in the message", func() {
			failures := captureFailures(func() { Successfully(42, boom) })
			Expect(failures).To(HaveLen(1))
			Expect(failures[0].message).To(SatisfyAll(
				ContainSubstring("Unexpected error:"),
				ContainSubstring("boom"),
				HaveSuffix("occurred"),
			))
		})

		It("attributes the failure to the line that called Successfully", func() {
			var line int
			var file string
			failures := captureFailures(func() {
				_, file, line, _ = runtime.Caller(0)
				Successfully(42, boom)
			})
			Expect(failures).To(HaveLen(1))
			Expect(failures[0].location).To(SatisfyAll(
				HaveField("FileName", file),
				HaveField("LineNumber", line+1),
			))
		})

		It("attributes the failure to the calling line when the pair comes straight from a function", func() {
			fails := func() (string, error) { return "partial", boom }
			var line int
			var file string
			failures := captureFailures(func() {
				_, file, line, _ = runtime.Caller(0)
				_ = Successfully(fails())
			})
			Expect(failures).To(HaveLen(1))
			Expect(failures[0].location).To(SatisfyAll(
				HaveField("FileName", file),
				HaveField("LineNumber", line+1),
			))
		})

		It("stops the caller when the fail handler panics", func() {
			reached := false
			err := InterceptGomegaFailure(func() {
				Successfully(42, boom)
				reached = true
			})
			Expect(err).To(MatchError(ContainSubstring("boom")))
			Expect(reached).To(BeFalse())
		})

		Describe("the value returned once the fail handler returns", func() {
			It("is the zero int, even when a value came with the error", func() {
				var got int
				failures := captureFailures(func() { got = Successfully(42, boom) })
				Expect(failures).To(HaveLen(1))
				Expect(got).To(BeZero())
			})

			It("is the empty string", func() {
				var got string
				failures := captureFailures(func() { got = Successfully("partial", boom) })
				Expect(failures).To(HaveLen(1))
				Expect(got).To(BeEmpty())
			})

			It("is the zero struct", func() {
				var got widget
				failures := captureFailures(func() { got = Successfully(widget{Name: "sprocket"}, boom) })
				Expect(failures).To(HaveLen(1))
				Expect(got).To(BeZero())
			})

			It("is a nil pointer", func() {
				got := &widget{}
				failures := captureFailures(func() { got = Successfully(&widget{Name: "sprocket"}, boom) })
				Expect(failures).To(HaveLen(1))
				Expect(got).To(BeNil())
			})
		})
	})
})
