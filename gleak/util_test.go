package gleak

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

var _ = Describe("utilities", func() {

	Context("G(oroutine) descriptions", func() {

		It("returns an error for actual <nil>", func() {
			Expect(func() { _, _ = G(nil, "foo") }).NotTo(Panic())
			Expect(G(nil, "foo")).Error().To(MatchError("foo matcher expects a Goroutine or *Goroutine.  Got:\n    <nil>: nil"))
		})

		It("returns an error when passing something that's not a goroutine by any means", func() {
			Expect(func() { _, _ = G("foobar", "foo") }).NotTo(Panic())
			Expect(G("foobar", "foo")).Error().To(MatchError("foo matcher expects a Goroutine or *Goroutine.  Got:\n    <string>: foobar"))
		})

		It("returns an error for a nil *Goroutine", func() {
			var nilGoroutine *Goroutine
			Expect(G(nilGoroutine, "foo")).Error().To(MatchError("foo matcher expects a Goroutine or *Goroutine.  Got:\n    <*goroutine.Goroutine | 0x0>: nil"))
		})

		DescribeTable("the goroutine matchers return an error for a nil *Goroutine",
			func(m types.GomegaMatcher, name string) {
				var nilGoroutine *Goroutine
				Expect(m.Match(nilGoroutine)).Error().To(MatchError(name + " matcher expects a Goroutine or *Goroutine.  Got:\n    <*goroutine.Goroutine | 0x0>: nil"))
			},
			Entry("IgnoringTopFunction", IgnoringTopFunction("foo.bar"), "IgnoringTopFunction"),
			Entry("IgnoringInBacktrace", IgnoringInBacktrace("foo.bar"), "IgnoringInBacktrace"),
			Entry("IgnoringGoroutines", IgnoringGoroutines(nil), "IgnoringGoroutines"),
			Entry("IgnoringCreator", IgnoringCreator("foo.bar"), "IgnoringCreator"),
		)

		It("returns a goroutine", func() {
			actual := Goroutine{ID: 42}
			g, err := G(actual, "foo")
			Expect(err).NotTo(HaveOccurred())
			Expect(g.ID).To(Equal(uint64(42)))

			g, err = G(&actual, "foo")
			Expect(err).NotTo(HaveOccurred())
			Expect(g.ID).To(Equal(uint64(42)))
		})

	})

	It("returns a list of Goroutine IDs in textual format", func() {
		Expect(goids(nil)).To(BeEmpty())
		Expect(goids([]Goroutine{
			{ID: 666},
			{ID: 42},
		})).To(Equal("42, 666"))
		Expect(goids([]Goroutine{
			{ID: 42},
		})).To(Equal("42"))
	})

})
