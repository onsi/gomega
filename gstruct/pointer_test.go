package gstruct_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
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

	It("should work with nested pointers", func() {
		i := 1
		ip := &i
		ipp := &ip
		Expect(ipp).Should(PointTo(PointTo(Equal(1))))
		Expect(ipp).ShouldNot(PointTo(PointTo(Equal(2))))
	})
})
