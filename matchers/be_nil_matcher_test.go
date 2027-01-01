package matchers_test

import (
	"unsafe"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("BeNil", func() {
	It("should succeed when passed nil", func() {
		Expect(nil).Should(BeNil())
	})

	It("should succeed when passed a typed nil", func() {
		var a []int
		Expect(a).Should(BeNil())
	})

	It("should succeed when passing nil pointer", func() {
		var f *struct{}
		Expect(f).Should(BeNil())
	})

	It("should succeed when passed a nil unsafe.Pointer", func() {
		var p unsafe.Pointer
		Expect(p).Should(BeNil())

		failures := InterceptGomegaFailures(func() {
			Expect(p).ShouldNot(BeNil())
		})
		Expect(failures).Should(ConsistOf("Expected\n    <unsafe.Pointer>: (unsafe.Pointer)(nil)\nnot to be nil"))
	})

	It("should not succeed when passed a non-nil unsafe.Pointer", func() {
		i := 1
		Expect(unsafe.Pointer(&i)).ShouldNot(BeNil())
	})

	It("should not succeed when not passed nil", func() {
		Expect(0).ShouldNot(BeNil())
		Expect(false).ShouldNot(BeNil())
		Expect("").ShouldNot(BeNil())
	})
})
