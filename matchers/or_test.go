package matchers_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/format"
	. "github.com/onsi/gomega/matchers"
)

type boomError string

func (e boomError) Error() string { return string(e) }

type beEvenMatcher struct{}

func (beEvenMatcher) Match(actual any) (bool, error) { return actual.(int)%2 == 0, nil }
func (beEvenMatcher) FailureMessage(actual any) string {
	return fmt.Sprintf("expected %d to be even", actual)
}
func (beEvenMatcher) NegatedFailureMessage(actual any) string {
	return fmt.Sprintf("expected %d not to be even", actual)
}

type beFrobbedMatcher struct{}

func (beFrobbedMatcher) Match(actual any) (bool, error) { return false, nil }
func (beFrobbedMatcher) FailureMessage(actual any) string {
	return format.Message(actual, "to be frobbed") + "\n"
}
func (beFrobbedMatcher) NegatedFailureMessage(actual any) string {
	return format.Message(actual, "not to be frobbed") + "\n"
}

var _ = Describe("OrMatcher", func() {
	It("works with positive cases", func() {
		Expect(input).To(Or(true1))
		Expect(input).To(Or(true1, true2))
		Expect(input).To(Or(true1, false1))
		Expect(input).To(Or(false1, true2))
		Expect(input).To(Or(true1, true2, true3))
		Expect(input).To(Or(true1, true2, false3))
		Expect(input).To(Or(true1, false2, true3))
		Expect(input).To(Or(false1, true2, true3))
		Expect(input).To(Or(true1, false2, false3))
		Expect(input).To(Or(false1, false2, true3))

		// use alias
		Expect(input).To(SatisfyAny(false1, false2, true3))
	})

	It("stops on errors", func() {
		failuresMessages := InterceptGomegaFailures(func() {
			Expect(input).To(Or(Panic(), true1))
		})
		Expect(failuresMessages).To(Equal([]string{"PanicMatcher expects a function.  Got:\n    <string>: hi"}))
	})

	It("works with negative cases", func() {
		Expect(input).ToNot(Or())
		Expect(input).ToNot(Or(false1))
		Expect(input).ToNot(Or(false1, false2))
		Expect(input).ToNot(Or(false1, false2, false3))
	})

	Context("failure messages", func() {
		It("prints [] after the heading when there are no matchers", func() {
			Expect(Or().FailureMessage(input)).To(Equal("Expected\n    <string>: hi\nTo satisfy at least one of these matchers: []"))
		})

		When("match fails", func() {
			It("gives a descriptive message", func() {
				verifyFailureMessage(Or(false1, false2), input,
					`To satisfy at least one of these matchers:
- to have length 1
- to equal
      <string>: hip`)
			})

			It("lists a matcher that reads the actual, such as Succeed, with its own message", func() {
				m := Or(Succeed(), MatchError("bang"))
				Expect(m.Match(boomError("boom"))).To(BeFalse())
				Expect(m.FailureMessage(boomError("boom"))).To(Equal("Expected\n    <matchers_test.boomError>: \n    boom\n    boom\n" +
					"To satisfy at least one of these matchers:\n" +
					"- Expected success, but got an error:\n      <matchers_test.boomError>: \n      boom\n      boom\n" +
					"- to match error\n      <string>: bang"))
			})

			It("trims the header from each nested message when the actual is a map", func() {
				m := Or(HaveLen(1), HaveKey("zulu"))
				actual := map[string]int{"golf": 7, "alpha": 1, "hotel": 8, "charlie": 3, "echo": 5, "bravo": 2, "foxtrot": 6, "delta": 4}
				Expect(m.Match(actual)).To(BeFalse())
				Expect(m.FailureMessage(actual)).To(Equal(`Expected
    <map[string]int | len:8>: {"alpha": 1, "bravo": 2, "charlie": 3, "delta": 4, "echo": 5, "foxtrot": 6, "golf": 7, "hotel": 8}
To satisfy at least one of these matchers:
- to have length 1
- to have key
      <string>: zulu`))
			})

			It("indents the message of a nested Or under its bullet", func() {
				m := Or(Or(Equal(1), Equal(2)), Equal(4))
				Expect(m.Match(3)).To(BeFalse())
				Expect(m.FailureMessage(3)).To(Equal(`Expected
    <int>: 3
To satisfy at least one of these matchers:
- To satisfy at least one of these matchers:
  - to equal
        <int>: 1
  - to equal
        <int>: 2
- to equal
      <int>: 4`))
			})

			It("keeps a nested message that does not start with the standard header whole", func() {
				m := Or(beEvenMatcher{}, Equal(4))
				Expect(m.Match(3)).To(BeFalse())
				Expect(m.FailureMessage(3)).To(Equal(`Expected
    <int>: 3
To satisfy at least one of these matchers:
- expected 3 to be even
- to equal
      <int>: 4`))
			})

			It("drops the trailing newline of a nested message instead of indenting it into an empty line", func() {
				m := Or(beFrobbedMatcher{}, Equal(4))
				Expect(m.Match(3)).To(BeFalse())
				Expect(m.FailureMessage(3)).To(Equal(`Expected
    <int>: 3
To satisfy at least one of these matchers:
- to be frobbed
- to equal
      <int>: 4`))
			})
		})

		When("match succeeds, but expected it to fail", func() {
			It("gives a descriptive message", func() {
				verifyFailureMessage(Not(Or(true1, true2)), input, `not to have length 2`)
			})
		})
	})

	Context("MatchMayChangeInTheFuture", func() {
		Context("Match returned false", func() {
			It("returns true if any of the matchers could change", func() {
				// 3 matchers, all return false, and all could change
				m := Or(BeNil(), Equal("hip"), HaveLen(1))
				Expect(m.Match("hi")).To(BeFalse())
				Expect(m.(*OrMatcher).MatchMayChangeInTheFuture("hi")).To(BeTrue()) // all 3 of these matchers default to 'true'
			})
			It("returns false if none of the matchers could change", func() {
				// empty Or() has the property of never matching, and never can change since there are no sub-matchers that could change
				m := Or()
				Expect(m.Match("anything")).To(BeFalse())
				Expect(m.(*OrMatcher).MatchMayChangeInTheFuture("anything")).To(BeFalse())

				// Or() with 3 sub-matchers that return false, and can't change
				m = Or(Or(), Or(), Or())
				Expect(m.Match("hi")).To(BeFalse())
				Expect(m.(*OrMatcher).MatchMayChangeInTheFuture("hi")).To(BeFalse()) // the 3 empty Or()'s won't change
			})
		})
		Context("Match returned true", func() {
			Context("returns value of the successful matcher", func() {
				It("false if successful matcher not going to change", func() {
					// 3 matchers: 1st returns false, 2nd returns true and is not going to change, 3rd is never called
					m := Or(BeNil(), And(), Equal(1))
					Expect(m.Match("hi")).To(BeTrue())
					Expect(m.(*OrMatcher).MatchMayChangeInTheFuture("hi")).To(BeFalse())
				})
				It("true if successful matcher indicates it might change", func() {
					// 3 matchers: 1st returns false, 2nd returns true and "might" change, 3rd is never called
					m := Or(Not(BeNil()), Equal("hi"), Equal(1))
					Expect(m.Match("hi")).To(BeTrue())
					Expect(m.(*OrMatcher).MatchMayChangeInTheFuture("hi")).To(BeTrue()) // Equal("hi") indicates it might change
				})
			})
		})
	})
})
