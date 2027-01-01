package gstruct_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gcustom"
	. "github.com/onsi/gomega/gstruct"
	"github.com/onsi/gomega/types"
)

var _ = Describe("PointTo", func() {
	It("should fail when passed nil", func() {
		var p *struct{}
		Expect(p).Should(BeNil())
	})

	It("should succeed when passed non-nil pointer", func() {
		var s struct{}
		Expect(&s).Should(PointTo(Ignore()))
	})

	It("should unwrap the pointee value", func() {
		i := 1
		Expect(&i).Should(PointTo(Equal(1)))
		Expect(&i).ShouldNot(PointTo(Equal(2)))
	})

	It("should show the matcher's failure message when it does not match", func() {
		i := 1
		failures := InterceptGomegaFailures(func() {
			Expect(&i).Should(PointTo(Equal(2)))
		})
		Expect(failures).Should(ConsistOf("Expected\n    <int>: 1\nto equal\n    <int>: 2"))
	})

	It("should report the matcher's error without asking it for a failure message", func() {
		i := 1
		failures := InterceptGomegaFailures(func() {
			Expect(&i).Should(PointTo(BeKeyOf(nil)))
		})
		Expect(failures).Should(ConsistOf("BeKeyOf matcher needs expected to be a map type"))
	})

	It("should show the pointed-to value when a negated assertion fails", func() {
		i := 1
		failures := InterceptGomegaFailures(func() {
			Expect(&i).ShouldNot(PointTo(Equal(1)))
			Expect(&i).Should(Not(PointTo(Equal(1))))
		})
		message := "Expected\n    <int>: 1\nnot to equal\n    <int>: 1"
		Expect(failures).Should(HaveExactElements(message, message))
	})

	It("should show the value behind nested pointers when a negated assertion fails", func() {
		i := 1
		ip := &i
		failures := InterceptGomegaFailures(func() {
			Expect(&ip).ShouldNot(PointTo(PointTo(Equal(1))))
		})
		Expect(failures).Should(ConsistOf("Expected\n    <int>: 1\nnot to equal\n    <int>: 1"))
	})

	It("should not panic when asked for a negated failure message without a value to point to", func() {
		var p *int
		Expect(PointTo(Equal(1)).NegatedFailureMessage(p)).Should(Equal("Expected\n    <*int | 0x0>: nil\nnot to equal\n    <int>: 1"))
		Expect(PointTo(Equal(1)).NegatedFailureMessage(2)).Should(Equal("Expected\n    <int>: 2\nnot to equal\n    <int>: 1"))
		Expect(PointTo(Equal(1)).NegatedFailureMessage(nil)).Should(Equal("Expected\n    <nil>: nil\nnot to equal\n    <int>: 1"))
	})

	Describe("asking for the failure message after an error, as a matcher that wraps PointTo might", func() {
		expectTheErrorsText := func(matcher types.GomegaMatcher, actual any) {
			GinkgoHelper()
			success, err := matcher.Match(actual)
			Expect(success).Should(BeFalse())
			Expect(err).Should(HaveOccurred())
			Expect(matcher.FailureMessage(actual)).Should(Equal(err.Error()))
		}

		It("should give the text of the inner matcher's error", func() {
			i := 1
			expectTheErrorsText(PointTo(HaveLen(1)), &i)
		})

		It("should give the text of the error for an actual that is not a pointer", func() {
			expectTheErrorsText(PointTo(Equal(1)), 1)
		})

		It("should not give the message of an earlier failure", func() {
			var p *int
			matcher := PointTo(HaveLen(1))

			Expect(matcher.Match(p)).Should(BeFalse())
			expectTheErrorsText(matcher, 1)

			Expect(matcher.Match(p)).Should(BeFalse())
			i := 1
			expectTheErrorsText(matcher, &i)
		})
	})

	It("should keep no failure message from an earlier match", func() {
		var p *int
		i, two := 1, 2
		matcher := PointTo(gcustom.MakeMatcher(func(actual int) (bool, error) {
			if actual == 2 {
				panic("boom")
			}
			return true, nil
		}))

		Expect(matcher.Match(p)).Should(BeFalse())
		Expect(matcher.Match(&i)).Should(BeTrue())
		Expect(matcher.FailureMessage(&i)).Should(BeEmpty())

		Expect(matcher.Match(p)).Should(BeFalse())
		Expect(func() { matcher.Match(&two) }).Should(PanicWith("boom"))
		Expect(matcher.FailureMessage(&two)).Should(BeEmpty())
	})

	It("should work with nested pointers", func() {
		i := 1
		ip := &i
		ipp := &ip
		Expect(ipp).Should(PointTo(PointTo(Equal(1))))
		Expect(ipp).ShouldNot(PointTo(PointTo(Equal(2))))
	})
})
