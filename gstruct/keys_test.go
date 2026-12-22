package gstruct_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
)

var _ = Describe("Map", func() {
	allKeys := map[string]string{"A": "a", "B": "b"}
	missingKeys := map[string]string{"A": "a"}
	extraKeys := map[string]string{"A": "a", "B": "b", "C": "c"}
	emptyKeys := map[string]string{}

	It("should strictly match all keys", func() {
		m := MatchAllKeys(Keys{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allKeys).Should(m, "should match all keys")
		Expect(missingKeys).ShouldNot(m, "should fail with missing keys")
		Expect(extraKeys).ShouldNot(m, "should fail with extra keys")
		Expect(emptyKeys).ShouldNot(m, "should fail with empty keys")

		m = MatchAllKeys(Keys{
			"A": Equal("a"),
			"B": Equal("fail"),
		})
		Expect(allKeys).ShouldNot(m, "should run nested matchers")
	})

	It("should handle empty maps", func() {
		m := MatchAllKeys(Keys{})
		Expect(map[string]string{}).Should(m, "should handle empty maps")
		Expect(allKeys).ShouldNot(m, "should fail with extra keys")
	})

	It("should ignore missing keys", func() {
		m := MatchKeys(IgnoreMissing, Keys{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allKeys).Should(m, "should match all keys")
		Expect(missingKeys).Should(m, "should ignore missing keys")
		Expect(extraKeys).ShouldNot(m, "should fail with extra keys")
		Expect(emptyKeys).Should(m, "should match empty keys")
	})

	It("should ignore extra keys", func() {
		m := MatchKeys(IgnoreExtras, Keys{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allKeys).Should(m, "should match all keys")
		Expect(missingKeys).ShouldNot(m, "should fail with missing keys")
		Expect(extraKeys).Should(m, "should ignore extra keys")
		Expect(emptyKeys).ShouldNot(m, "should fail with empty keys")
	})

	It("should ignore missing and extra keys", func() {
		m := MatchKeys(IgnoreMissing|IgnoreExtras, Keys{
			"B": Equal("b"),
			"A": Equal("a"),
		})
		Expect(allKeys).Should(m, "should match all keys")
		Expect(missingKeys).Should(m, "should ignore missing keys")
		Expect(extraKeys).Should(m, "should ignore extra keys")
		Expect(emptyKeys).Should(m, "should match empty keys")

		m = MatchKeys(IgnoreMissing|IgnoreExtras, Keys{
			"A": Equal("a"),
			"B": Equal("fail"),
		})
		Expect(allKeys).ShouldNot(m, "should run nested matchers")
	})

	It("should produce sensible error messages", func() {
		m := MatchAllKeys(Keys{
			"B": Equal("b"),
			"A": Equal("a"),
		})

		actual := map[string]string{"A": "b", "C": "c"}

		//Because the order of the constituent errors can't be guaranteed,
		//we do a number of checks to make sure everything's included
		m.Match(actual)
		Expect(m.FailureMessage(actual)).Should(HavePrefix(
			"Expected\n    <map[string]string | len:2>: {\"A\": \"b\", \"C\": \"c\"}\nto match keys: {\n",
		))
		Expect(m.FailureMessage(actual)).Should(ContainSubstring(
			".\"A\":\n	Expected\n	    <string>: b\n	to equal\n	    <string>: a\n",
		))
		Expect(m.FailureMessage(actual)).Should(ContainSubstring(
			"missing expected key B\n",
		))
		Expect(m.FailureMessage(actual)).Should(ContainSubstring(
			".\"C\":\n	unexpected key C: map[",
		))
	})

	It("should error when the actual is nil or not a map", func() {
		for _, actual := range []any{nil, 3, []string{"A"}} {
			success, err := MatchAllKeys(Keys{"A": Equal("a")}).Match(actual)
			Expect(success).To(BeFalse())
			Expect(err).To(MatchError(ContainSubstring("expected map")))
		}
	})

	Describe("failure message heading", func() {
		It("shows the actual map for MatchKeys", func() {
			m := MatchKeys(IgnoreExtras, Keys{"A": Equal("x")})
			Expect(m.Match(allKeys)).To(BeFalse())
			Expect(m.FailureMessage(allKeys)).To(Equal(
				"Expected\n    <map[string]string | len:2>: {\"A\": \"a\", \"B\": \"b\"}\n" +
					"to match keys: {\n" +
					".\"A\":\n\tExpected\n\t    <string>: a\n\tto equal\n\t    <string>: x\n" +
					"}\n",
			))
		})

		It("shows the actual map for MatchAllKeys", func() {
			m := MatchAllKeys(Keys{"A": Equal("x"), "B": Equal("b")})
			Expect(m.Match(allKeys)).To(BeFalse())
			Expect(m.FailureMessage(allKeys)).To(HavePrefix(
				"Expected\n    <map[string]string | len:2>: {\"A\": \"a\", \"B\": \"b\"}\nto match keys: {\n",
			))
		})
	})
})
