package gstruct_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
)

type runnableStatus struct {
	Phase string
	Count int
}

type runnable struct {
	Name   string
	Status runnableStatus
}

var _ = Describe("Struct", func() {
	allFields := struct{ A, B string }{"a", "b"}
	missingFields := struct{ A string }{"a"}
	extraFields := struct{ A, B, C, D string }{"a", "b", "c", "d"}
	extraUnexportedFields := struct{ A, B, c, d string }{"a", "b", "c", "d"}
	emptyFields := struct{ A, B string }{}

	It("should strictly match all fields", func() {
		m := MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allFields).Should(m, "should match all fields")
		Expect(missingFields).ShouldNot(m, "should fail with missing fields")
		Expect(extraFields).ShouldNot(m, "should fail with extra fields")
		Expect(extraUnexportedFields).ShouldNot(m, "should fail with extra unexported fields")
		Expect(emptyFields).ShouldNot(m, "should fail with empty fields")

		m = MatchAllFields(Fields{
			"A": Equal("a"),
			"B": Equal("fail"),
		})
		Expect(allFields).ShouldNot(m, "should run nested matchers")
	})

	It("should handle empty structs", func() {
		m := MatchAllFields(Fields{})
		Expect(struct{}{}).Should(m, "should handle empty structs")
		Expect(allFields).ShouldNot(m, "should fail with extra fields")
	})

	It("should ignore missing fields", func() {
		m := MatchFields(IgnoreMissing, Fields{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allFields).Should(m, "should match all fields")
		Expect(missingFields).Should(m, "should ignore missing fields")
		Expect(extraFields).ShouldNot(m, "should fail with extra fields")
		Expect(extraUnexportedFields).ShouldNot(m, "should fail extra unexported fields")
		Expect(emptyFields).ShouldNot(m, "should fail with empty fields")
	})

	It("should ignore extra fields", func() {
		m := MatchFields(IgnoreExtras, Fields{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allFields).Should(m, "should match all fields")
		Expect(missingFields).ShouldNot(m, "should fail with missing fields")
		Expect(extraFields).Should(m, "should ignore extra fields")
		Expect(extraUnexportedFields).Should(m, "should ignore unexported extra fields")
		Expect(emptyFields).ShouldNot(m, "should fail with empty fields")
	})

	It("should ignore unexported extra fields", func() {
		m := MatchFields(IgnoreUnexportedExtras, Fields{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allFields).Should(m, "should match all fields")
		Expect(missingFields).ShouldNot(m, "should fail with missing fields")
		Expect(extraFields).ShouldNot(m, "should fail with exported extra fields")
		Expect(extraUnexportedFields).Should(m, "should ignore unexported extra fields")
		Expect(emptyFields).ShouldNot(m, "should fail with empty fields")
	})

	It("should ignore ignored fields", func() {
		m := MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(extraFields).ShouldNot(m, "should fail with exported extra fields")

		m = MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
			"C": Ignore(),
		})
		Expect(extraFields).ShouldNot(m, "should fail with exported extra fields partially ignored")

		m = MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
			"C": Ignore(),
			"D": Ignore(),
		})
		Expect(extraFields).Should(m, "should match with all remaining fields ignored")
	})

	It("should ignore ignored unexported fields", func() {
		m := MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(extraUnexportedFields).ShouldNot(m, "should fail with exported extra fields")

		m = MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
			"c": Ignore(),
		})
		Expect(extraUnexportedFields).ShouldNot(m, "should fail with exported extra fields partially ignored")

		m = MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
			"c": Ignore(),
			"d": Ignore(),
		})
		Expect(extraUnexportedFields).Should(m, "should match with all remaining fields ignored")

		m = MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
			"c": Ignore(),
			"d": Reject(),
		})
		Expect(extraUnexportedFields).ShouldNot(m, "should fail if we used Reject() on an unexported field")
	})

	It("should ignore missing and extra fields", func() {
		m := MatchFields(IgnoreMissing|IgnoreExtras, Fields{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allFields).Should(m, "should match all fields")
		Expect(missingFields).Should(m, "should ignore missing fields")
		Expect(extraFields).Should(m, "should ignore extra fields")
		Expect(extraUnexportedFields).Should(m, "should ignore unexported extra fields")
		Expect(emptyFields).ShouldNot(m, "should fail with empty fields")

		m = MatchFields(IgnoreMissing|IgnoreExtras, Fields{
			"A": Equal("a"),
			"B": Equal("fail"),
		})
		Expect(allFields).ShouldNot(m, "should run nested matchers")
	})

	It("should produce sensible error messages", func() {
		m := MatchAllFields(Fields{
			"B": Equal("b"),
			"A": Equal("a"),
		})

		actual := struct{ A, C string }{A: "b", C: "c"}

		//Because the order of the constituent errors can't be guaranteed,
		//we do a number of checks to make sure everything's included
		m.Match(actual)
		Expect(m.FailureMessage(actual)).Should(HavePrefix(
			"Expected\n    <struct { A string; C string }>: {A: \"b\", C: \"c\"}\nto match fields: {\n",
		))
		Expect(m.FailureMessage(actual)).Should(ContainSubstring(
			".A:\n	Expected\n	    <string>: b\n	to equal\n	    <string>: a\n",
		))
		Expect(m.FailureMessage(actual)).Should(ContainSubstring(
			"missing expected field B\n",
		))
		Expect(m.FailureMessage(actual)).Should(ContainSubstring(
			".C:\n	unexpected field C: {A:b C:c}",
		))
	})

	It("should error when the actual is nil or not a struct", func() {
		for _, actual := range []any{nil, 3, map[string]string{"A": "a"}} {
			success, err := MatchAllFields(Fields{"A": Equal("a")}).Match(actual)
			Expect(success).To(BeFalse())
			Expect(err).To(MatchError(ContainSubstring("expected struct")))
		}
	})

	It("should keep polling while the actual is nil", func() {
		calls := 0
		Eventually(func() any {
			calls++
			if calls < 3 {
				return nil
			}
			return struct{ A string }{A: "a"}
		}).Should(MatchAllFields(Fields{"A": Equal("a")}))
	})

	Describe("failure message heading", func() {
		var status runnableStatus

		BeforeEach(func() {
			status = runnableStatus{Phase: "Running", Count: 2}
		})

		It("shows the actual struct for MatchFields", func() {
			m := MatchFields(IgnoreExtras, Fields{"Phase": Equal("Done")})
			Expect(m.Match(status)).To(BeFalse())
			Expect(m.FailureMessage(status)).To(Equal(
				"Expected\n    <gstruct_test.runnableStatus>: {Phase: \"Running\", Count: 2}\n" +
					"to match fields: {\n" +
					".Phase:\n\tExpected\n\t    <string>: Running\n\tto equal\n\t    <string>: Done\n" +
					"}\n",
			))
		})

		It("shows the actual struct for MatchAllFields", func() {
			m := MatchAllFields(Fields{"Phase": Equal("Done"), "Count": Equal(2)})
			Expect(m.Match(status)).To(BeFalse())
			Expect(m.FailureMessage(status)).To(HavePrefix(
				"Expected\n    <gstruct_test.runnableStatus>: {Phase: \"Running\", Count: 2}\nto match fields: {\n",
			))
		})

		It("shows the struct a pointer points to for PointTo(MatchFields(...))", func() {
			m := PointTo(MatchFields(IgnoreExtras, Fields{"Phase": Equal("Done")}))
			Expect(m.Match(&status)).To(BeFalse())
			Expect(m.FailureMessage(&status)).To(HavePrefix(
				"Expected\n    <gstruct_test.runnableStatus>: {Phase: \"Running\", Count: 2}\nto match fields: {\n",
			))
			Expect(m.FailureMessage(&status)).To(ContainSubstring(
				".Phase:\n\tExpected\n\t    <string>: Running\n\tto equal\n\t    <string>: Done\n",
			))
		})

		It("shows the whole outer struct, nested struct included, and names the inner failure's path", func() {
			r := runnable{Name: "job", Status: status}
			m := MatchAllFields(Fields{
				"Name": Equal("job"),
				"Status": MatchFields(IgnoreExtras, Fields{
					"Phase": Equal("Done"),
				}),
			})
			Expect(m.Match(r)).To(BeFalse())
			Expect(m.FailureMessage(r)).To(HavePrefix(
				"Expected\n    <gstruct_test.runnable>: {\n        Name: \"job\",\n        Status: {Phase: \"Running\", Count: 2},\n    }\nto match fields: {\n",
			))
			Expect(m.FailureMessage(r)).To(ContainSubstring(
				".Status.Phase:\n\tExpected\n\t    <string>: Running\n\tto equal\n\t    <string>: Done\n",
			))
		})
	})
})
