package matchers_test

import (
	"fmt"
	"time"
	"unsafe"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/matchers/internal/miter"
)

var _ = Describe("ContainMap", func() {
	var (
		stringKeys map[string]int
		objKeys    map[*myCustomType]*myCustomType

		customA *myCustomType
		customB *myCustomType
	)
	BeforeEach(func() {
		stringKeys = map[string]int{"foo": 2, "bar": 3, "baz": 4}

		customA = &myCustomType{s: "a", n: 2, f: 2.3, arr: []string{"ice", "cream"}}
		customB = &myCustomType{s: "b", n: 4, f: 3.1, arr: []string{"cake"}}
		objKeys = map[*myCustomType]*myCustomType{customA: customA, customB: customA}
	})

	When("passed a map", func() {
		It("succeeds if every expected entry is in actual, and extra entries in actual are fine", func() {
			Expect(stringKeys).Should(ContainMap(map[string]int{"foo": 2}))
			Expect(stringKeys).Should(ContainMap(map[string]int{"foo": 2, "baz": 4}))
			Expect(stringKeys).Should(ContainMap(stringKeys))
		})

		It("fails if an expected key is missing or has a different value", func() {
			Expect(stringKeys).ShouldNot(ContainMap(map[string]int{"qux": 2}))
			Expect(stringKeys).ShouldNot(ContainMap(map[string]int{"foo": 3}))
			Expect(stringKeys).ShouldNot(ContainMap(map[string]int{"foo": 2, "qux": 2}))
			Expect(stringKeys).ShouldNot(ContainMap(map[string]int{"foo": 2, "bar": 4}))
			Expect(map[string]int{"foo": 2}).ShouldNot(ContainMap(stringKeys))
		})

		It("always succeeds when expected is empty", func() {
			Expect(stringKeys).Should(ContainMap(map[string]int{}))
			Expect(map[string]int{}).Should(ContainMap(map[string]int{}))
			Expect(map[string]int{}).ShouldNot(ContainMap(stringKeys))
		})

		It("treats a correctly typed nil map as empty", func() {
			var nilMap map[string]int
			Expect(nilMap).ShouldNot(ContainMap(stringKeys))
			Expect(nilMap).Should(ContainMap(map[string]int{}))
			Expect(nilMap).Should(ContainMap(nilMap))
			Expect(stringKeys).Should(ContainMap(nilMap))
		})

		It("compares keys and values with Equal, so their types must match", func() {
			Expect(map[string]int64{"a": 1}).ShouldNot(ContainMap(map[string]int{"a": 1}))
			Expect(map[string]int64{"a": 1}).Should(ContainMap(map[string]any{"a": BeNumerically("==", 1)}))
			Expect(map[int64]string{1: "a"}).ShouldNot(ContainMap(map[int]string{1: "a"}))
			Expect(map[any]int{1: 1}).Should(ContainMap(map[any]int{1: 1}))
			Expect(map[any]int{1: 1}).ShouldNot(ContainMap(map[any]int{int64(1): 1}))

			type Pair [2]int
			Expect(map[Pair]int{{1, 2}: 3}).Should(ContainMap(map[Pair]int{{1, 2}: 3}))
			Expect(map[Pair]int{{1, 2}: 3}).ShouldNot(ContainMap(map[[2]int]int{{1, 2}: 3}))
		})

		It("works across map types when the entries compare equal", func() {
			Expect(map[string]any{"a": 1, "b": "text"}).Should(ContainMap(map[string]int{"a": 1}))
			Expect(map[string]any{"a": 1, "b": "text"}).Should(ContainMap(map[any]any{"b": "text"}))
			Expect(map[string]any{"a": 1, "b": "text"}).ShouldNot(ContainMap(map[string]int{"b": 1}))
		})

		It("compares struct keys made only of scalars", func() {
			type point struct{ X, Y int }
			type segment struct {
				From, To point
				Label    string
			}
			actual := map[segment]int{{point{0, 0}, point{1, 1}, "diag"}: 1}
			Expect(actual).Should(ContainMap(map[segment]int{{point{0, 0}, point{1, 1}, "diag"}: 1}))
			Expect(actual).ShouldNot(ContainMap(map[segment]int{{point{0, 0}, point{1, 2}, "diag"}: 1}))
			Expect(actual).ShouldNot(ContainMap(map[segment]int{{point{0, 0}, point{1, 1}, "diag"}: 2}))
			Expect(actual).ShouldNot(ContainMap(map[point]int{{0, 0}: 1}))
			Expect(map[any]int{point{1, 2}: 1}).Should(ContainMap(map[any]int{point{1, 2}: 1}))
			Expect(map[any]int{point{1, 2}: 1}).ShouldNot(ContainMap(map[any]int{point{2, 1}: 1}))
		})

		It("compares pointer keys with DeepEqual, finding keys that are equal but not ==", func() {
			Expect(objKeys).Should(ContainMap(map[*myCustomType]*myCustomType{customA: customA}))
			Expect(objKeys).Should(ContainMap(map[*myCustomType]*myCustomType{
				{s: "b", n: 4, f: 3.1, arr: []string{"cake"}}: {s: "a", n: 2, f: 2.3, arr: []string{"ice", "cream"}},
			}))
			Expect(objKeys).ShouldNot(ContainMap(map[*myCustomType]*myCustomType{customA: customB}))
			Expect(objKeys).ShouldNot(ContainMap(map[*myCustomType]*myCustomType{
				{s: "b", n: 4, f: 3.1, arr: []string{"pie"}}: customA,
			}))
		})

		It("compares struct keys with interface fields as Equal would", func() {
			type S struct{ I any }
			Expect(map[S]int{{I: int64(1)}: 1}).ShouldNot(ContainMap(map[S]int{{I: 1}: 1}))
			Expect(map[S]int{{I: 1}: 1}).Should(ContainMap(map[S]int{{I: 1}: 1}))

			a, b := 7, 7
			Expect(map[S]int{{I: &a}: 1}).Should(ContainMap(map[S]int{{I: &b}: 1}))
			Expect(map[S]int{{I: &a}: 1}).ShouldNot(ContainMap(map[S]int{{I: &b}: 2}))
			Expect(map[S]int{{I: &a}: 1}).Should(ContainMap(map[S]int{{I: &a}: 1}))
		})

		It("compares array keys of pointers as Equal would", func() {
			a, b, c := 7, 7, 8
			Expect(map[[1]*int]int{{&a}: 1}).Should(ContainMap(map[[1]*int]int{{&b}: 1}))
			Expect(map[[1]*int]int{{&a}: 1}).ShouldNot(ContainMap(map[[1]*int]int{{&c}: 1}))
			Expect(map[[1]*int]int{{&a}: 1}).ShouldNot(ContainMap(map[[1]*int]int{{&b}: 2}))
		})

		It("compares struct keys with blank fields as Equal would", func() {
			type S struct {
				_ int
				A int
			}
			plain, blank := S{A: 1}, S{A: 1}
			*(*int)(unsafe.Pointer(&blank)) = 5
			Expect(map[S]int{blank: 1}).ShouldNot(HaveKeyWithValue(plain, 1))
			Expect(map[S]int{blank: 1}).ShouldNot(ContainMap(map[S]int{plain: 1}))
			Expect(map[S]int{blank: 1}).Should(ContainMap(map[S]int{blank: 1}))
		})

		It("looks up plain keys in maps with a non-empty interface key type without panicking", func() {
			actual := map[fmt.Stringer]int{time.Second: 1}
			Expect(actual).ShouldNot(HaveKeyWithValue("a", 1))
			Expect(actual).ShouldNot(ContainMap(map[string]int{"a": 1}))
			Expect(actual).ShouldNot(ContainMap(map[int]int{1: 1}))
			Expect(actual).Should(ContainMap(map[time.Duration]int{time.Second: 1}))
			Expect(actual).ShouldNot(ContainMap(map[time.Duration]int{time.Second: 2}))
			Expect(actual).ShouldNot(ContainMap(map[time.Duration]int{time.Minute: 1}))
		})

		It("succeeds if any of several DeepEqual keys has the expected value", func() {
			a1, a2 := &myCustomType{s: "a"}, &myCustomType{s: "a"}
			actual := map[*myCustomType]int{a1: 1, a2: 2}
			Expect(actual).Should(ContainMap(map[*myCustomType]int{{s: "a"}: 1}))
			Expect(actual).Should(ContainMap(map[*myCustomType]int{{s: "a"}: 2}))
			Expect(actual).ShouldNot(ContainMap(map[*myCustomType]int{{s: "a"}: 3}))
		})

		It("compares typed nil pointers as values with Equal", func() {
			actual := map[string]*myCustomType{"p": nil, "q": customA}
			Expect(actual).Should(ContainMap(map[string]*myCustomType{"p": nil}))
			Expect(actual).ShouldNot(ContainMap(map[string]*myCustomType{"p": customA}))
			Expect(actual).ShouldNot(ContainMap(map[string]*myCustomType{"q": nil}))
		})
	})

	When("a value in expected is nil", func() {
		It("errors if the value in actual is also nil, as Equal(nil) does", func() {
			success, err := ContainMap(map[string]any{"k": nil}).Match(map[string]any{"k": nil})
			Expect(success).Should(BeFalse())
			Expect(err).Should(MatchError(And(
				HavePrefix("ContainMap's value matcher for key\n    <string>: k\nfailed with:\n"),
				ContainSubstring("Refusing to compare <nil> to <nil>"),
				ContainSubstring("BeNil()"),
			)))

			_, hkvErr := HaveKeyWithValue("k", nil).Match(map[string]any{"k": nil})
			Expect(hkvErr).Should(HaveOccurred())
		})

		It("is a mismatched value if the value in actual is not nil", func() {
			m := ContainMap(map[string]any{"k": nil})
			actual := map[string]any{"k": "v"}
			Expect(m.Match(actual)).Should(BeFalse())
			Expect(m.FailureMessage(actual)).Should(ContainSubstring("the mismatched values were\n    <string>: k\n"))
		})

		It("succeeds with BeNil() when the value in actual is nil", func() {
			Expect(map[string]any{"k": nil}).Should(ContainMap(map[string]any{"k": BeNil()}))
			Expect(map[string]any{"k": "v"}).ShouldNot(ContainMap(map[string]any{"k": BeNil()}))
		})
	})

	When("passed matchers as values", func() {
		It("passes each matching actual value through the matcher", func() {
			Expect(stringKeys).Should(ContainMap(map[string]any{
				"foo": BeNumerically(">", 1),
				"bar": 3,
			}))
			Expect(stringKeys).ShouldNot(ContainMap(map[string]any{"foo": BeNumerically("<", 1)}))
			Expect(stringKeys).ShouldNot(ContainMap(map[string]any{"qux": BeNumerically(">", 0)}))
		})

		It("errors, naming the key, if a value matcher errors and nothing else matched", func() {
			success, err := ContainMap(map[string]any{"foo": ContainSubstring("x")}).Match(stringKeys)
			Expect(success).Should(BeFalse())
			Expect(err).Should(MatchError(HavePrefix("ContainMap's value matcher for key\n    <string>: foo\nfailed with:\n    ")))
		})

		It("does not run the value matcher, or error, when the key is missing", func() {
			success, err := ContainMap(map[string]any{"qux": ContainSubstring("x")}).Match(stringKeys)
			Expect(success).Should(BeFalse())
			Expect(err).ShouldNot(HaveOccurred())
		})

		It("reports the same error whatever order the entries are visited in", func() {
			expected := map[string]any{"c": ContainSubstring("x"), "a": ContainSubstring("x"), "b": ContainSubstring("x")}
			for range 30 {
				_, err := ContainMap(expected).Match(map[string]int{"a": 1, "b": 2, "c": 3})
				Expect(err).Should(MatchError(HavePrefix("ContainMap's value matcher for key\n    <string>: a\n")))
			}
		})
	})

	When("passed matchers as keys", func() {
		It("succeeds if any matching key has a matching value", func() {
			Expect(stringKeys).Should(ContainMap(map[any]int{ContainSubstring("a"): 3}))
			Expect(stringKeys).Should(ContainMap(map[any]int{HavePrefix("ba"): 4}))
			Expect(stringKeys).ShouldNot(ContainMap(map[any]int{HavePrefix("ba"): 5}))
			Expect(stringKeys).ShouldNot(ContainMap(map[any]int{HavePrefix("q"): 3}))
		})

		It("lets one actual entry satisfy several expected entries", func() {
			Expect(map[string]int{"a": 1}).Should(ContainMap(map[any]int{"a": 1, MatchRegexp("^a"): 1}))
			Expect(map[string]int{"a": 1}).Should(ContainMap(map[any]int{MatchRegexp("^a$"): 1, ContainSubstring("a"): 1}))
		})

		It("reports the key matcher error for the smallest erroring text, whatever order keys are visited in", func() {
			expected := map[any]int{BeNumerically(">", 1): 5}
			for range 30 {
				_, err := ContainMap(expected).Match(map[any]int{"b": 1, "a": 1, "c": 1, "d": 1})
				Expect(err).Should(MatchError(ContainSubstring("<string>: a")))
			}
			if miter.HasIterators() {
				seq := func(yield func(any, int) bool) {
					_ = yield("b", 1) && yield("a", 1) && yield("c", 1)
				}
				_, err := ContainMap(expected).Match(seq)
				Expect(err).Should(MatchError(ContainSubstring("<string>: a")))
			}
		})

		It("succeeds if any matching key has a matching value despite key matcher errors on other keys", func() {
			actual := map[any]int{"a": 1, 2: 2, 3: 3}
			Expect(actual).Should(ContainMap(map[any]int{BeNumerically(">", 1): 2}))

			success, err := ContainMap(map[any]int{BeNumerically(">", 1): 5}).Match(actual)
			Expect(success).Should(BeFalse())
			Expect(err).Should(MatchError(ContainSubstring("ContainMap's key matcher for expected key")))
		})
	})

	When("used as a value matcher inside ContainMap", func() {
		var config map[string]any
		BeforeEach(func() {
			config = map[string]any{
				"name":   "gomega",
				"server": map[string]int{"port": 8080},
			}
		})

		It("matches nested maps partially", func() {
			Expect(config).Should(ContainMap(map[string]any{
				"name":   "gomega",
				"server": ContainMap(map[string]int{"port": 8080}),
			}))
			Expect(config).ShouldNot(ContainMap(map[string]any{
				"server": ContainMap(map[string]int{"port": 9090}),
			}))
		})

		It("nests the inner failure message and prints cleanly", func() {
			m := ContainMap(map[string]any{"server": ContainMap(map[string]int{"port": 9090})})
			Expect(m.Match(config)).Should(BeFalse())
			message := m.FailureMessage(config)
			Expect(message).Should(ContainSubstring(`the mismatched values were
    <string>: server
        Expected
            <map[string]int | len:1>: {"port": 8080}
        to contain map
            <map[string]int | len:1>: {"port": 9090}
        the mismatched values were
            <string>: port
                Expected
                    <int>: 8080
                to equal
                    <int>: 9090`))
			Expect(message).ShouldNot(ContainSubstring("reflect"))
			Expect(message).ShouldNot(ContainSubstring("typ_"))
			Expect(message).ShouldNot(ContainSubstring("ptr:"))
		})
	})

	Context("iterators", func() {
		BeforeEach(func() {
			if !miter.HasIterators() {
				Skip("iterators not available")
			}
		})

		When("actual is an iter.Seq2", func() {
			It("succeeds if the iterator produces every expected entry", func() {
				Expect(universalMapIter2).Should(ContainMap(map[string]int{"foo": 0, "bar": 42}))
				Expect(universalMapIter2).ShouldNot(ContainMap(map[string]int{"foo": 0, "bar": 999}))
				Expect(universalMapIter2).ShouldNot(ContainMap(map[string]int{"unknown": 0}))
				Expect(universalMapIter2).Should(ContainMap(map[any]any{ContainSubstring("ba"): BeNumerically(">", 600)}))
			})

			It("runs a single-use iterator once, however many expected entries scan it", func() {
				runs := 0
				singleUse := func(yield func(string, int) bool) {
					runs++
					if runs > 1 {
						return
					}
					_ = yield("foo", 1) && yield("bar", 2) && yield("baz", 3)
				}
				m := ContainMap(map[any]any{
					HavePrefix("f"):  1,
					HavePrefix("ba"): BeNumerically(">", 1),
					"bar":            2,
					"baz":            3,
					"qux":            4,
				})
				Expect(m.Match(singleUse)).Should(BeFalse())
				Expect(runs).Should(Equal(1))
				runs = 0
				Expect(m.FailureMessage(singleUse)).Should(ContainSubstring("the missing keys were\n    <[]interface {} | len:1, cap:1>: [<string>\"qux\"]"))
				Expect(runs).Should(Equal(1))
				runs = 0
				Expect(singleUse).Should(ContainMap(map[string]int{"foo": 1, "baz": 3}))
				Expect(runs).Should(Equal(1))
			})

			It("treats a correctly typed nil iterator as empty", func() {
				var nilIter2 func(func(string, int) bool)
				Expect(nilIter2).ShouldNot(ContainMap(universalMap))
				Expect(nilIter2).Should(ContainMap(map[string]int{}))
			})

			It("succeeds if any entry with a matching key has a matching value, for repeated keys", func() {
				actual := func(yield func(string, int) bool) {
					_ = yield("a", 1) && yield("a", 2) && yield("b", 3)
				}
				Expect(actual).Should(ContainMap(map[string]int{"a": 1}))
				Expect(actual).Should(ContainMap(map[string]int{"a": 2, "b": 3}))
				Expect(actual).ShouldNot(ContainMap(map[string]int{"a": 3}))
			})

			It("surfaces a matcher error only if no entry matched", func() {
				errorFirst := func(yield func(any, int) bool) {
					_ = yield("a", 1) && yield(2, 2) && yield("b", 3)
				}
				matchFirst := func(yield func(any, int) bool) {
					_ = yield(2, 2) && yield("a", 1) && yield("b", 3)
				}
				for _, actual := range []any{errorFirst, matchFirst} {
					Expect(actual).Should(ContainMap(map[any]int{BeNumerically(">", 1): 2}))

					_, err := ContainMap(map[any]int{BeNumerically(">", 1): 3}).Match(actual)
					Expect(err).Should(MatchError(ContainSubstring("ContainMap's key matcher")))
				}
			})
		})

		When("expected is an iter.Seq2", func() {
			It("checks every entry the iterator produces", func() {
				subset := func(yield func(string, int) bool) {
					_ = yield("foo", 0) && yield("bar", 42)
				}
				mismatch := func(yield func(string, int) bool) {
					_ = yield("foo", 999)
				}
				Expect(universalMap).Should(ContainMap(subset))
				Expect(universalMapIter2).Should(ContainMap(subset))
				Expect(universalMap).ShouldNot(ContainMap(mismatch))
				Expect(universalMap).Should(ContainMap(emptyIter2))
				Expect(emptyIter2).ShouldNot(ContainMap(universalMapIter2))
			})

			It("supports keys that cannot be map keys", func() {
				expected := func(yield func([]int, int) bool) {
					_ = yield([]int{1}, 1)
				}
				Expect(map[any]int{"a": 1}).ShouldNot(ContainMap(expected))
				Expect(func(yield func(any, int) bool) { _ = yield([]int{1}, 1) }).Should(ContainMap(expected))
			})

			It("supports matchers and repeated keys", func() {
				expected := func(yield func(any, any) bool) {
					_ = yield("foo", 0) && yield(HavePrefix("b"), BeNumerically(">", 10)) && yield("foo", BeNil())
				}
				Expect(universalMap).ShouldNot(ContainMap(expected))
				Expect(universalMap).Should(ContainMap(func(yield func(any, any) bool) {
					_ = yield("foo", 0) && yield(HavePrefix("b"), BeNumerically(">", 10)) && yield("foo", BeNumerically("<", 1))
				}))
			})
		})
	})

	When("passed invalid arguments", func() {
		It("errors if actual is not a map or iter.Seq2", func() {
			success, err := ContainMap(stringKeys).Match("not a map")
			Expect(success).Should(BeFalse())
			Expect(err).Should(MatchError("ContainMap matcher expects a map/iter.Seq2.  Got:\n    <string>: not a map"))

			_, err = ContainMap(stringKeys).Match([]string{"a"})
			Expect(err).Should(MatchError(HavePrefix("ContainMap matcher expects a map/iter.Seq2.  Got:\n")))

			_, err = ContainMap(stringKeys).Match(&stringKeys)
			Expect(err).Should(MatchError(HavePrefix("ContainMap matcher expects a map/iter.Seq2.  Got:\n    <*map[string]int | 0x")))

			if miter.HasIterators() {
				_, err = ContainMap(stringKeys).Match(universalIter)
				Expect(err).Should(MatchError(HavePrefix("ContainMap matcher expects a map/iter.Seq2.  Got:\n")))
			}
		})

		It("errors if actual is an untyped nil", func() {
			success, err := ContainMap(stringKeys).Match(nil)
			Expect(success).Should(BeFalse())
			Expect(err).Should(MatchError("ContainMap matcher expects a map/iter.Seq2.  Got:\n    <nil>: nil"))
		})

		It("errors, differently, if expected is not a map or iter.Seq2", func() {
			success, err := ContainMap("not a map").Match(stringKeys)
			Expect(success).Should(BeFalse())
			Expect(err).Should(MatchError("ContainMap matcher expects the expected value to be a map/iter.Seq2.  Got:\n    <string>: not a map"))

			_, err = ContainMap([]string{"a"}).Match(stringKeys)
			Expect(err).Should(MatchError(HavePrefix("ContainMap matcher expects the expected value to be a map/iter.Seq2.  Got:\n")))

			_, err = ContainMap(&stringKeys).Match(stringKeys)
			Expect(err).Should(MatchError(HavePrefix("ContainMap matcher expects the expected value to be a map/iter.Seq2.  Got:\n    <*map[string]int | 0x")))

			if miter.HasIterators() {
				_, err = ContainMap(universalIter).Match(stringKeys)
				Expect(err).Should(MatchError(HavePrefix("ContainMap matcher expects the expected value to be a map/iter.Seq2.  Got:\n")))
			}
		})

		It("errors if expected is an untyped nil", func() {
			success, err := ContainMap(nil).Match(stringKeys)
			Expect(success).Should(BeFalse())
			Expect(err).Should(MatchError("ContainMap matcher expects the expected value to be a map/iter.Seq2.  Got:\n    <nil>: nil"))
		})
	})

	Describe("FailureMessage", func() {
		It("reports missing keys", func() {
			actual := map[string]int{"foo": 2}
			m := ContainMap(map[string]int{"z": 1})
			Expect(m.Match(actual)).Should(BeFalse())
			Expect(m.FailureMessage(actual)).Should(Equal(`Expected
    <map[string]int | len:1>: {"foo": 2}
to contain map
    <map[string]int | len:1>: {"z": 1}
the missing keys were
    <[]interface {} | len:1, cap:1>: [<string>"z"]`))
		})

		It("reports mismatched values, with the value matcher's failure message", func() {
			m := ContainMap(map[string]any{"foo": 3, "bar": BeNumerically(">", 5)})
			Expect(m.Match(stringKeys)).Should(BeFalse())
			Expect(m.FailureMessage(stringKeys)).Should(ContainSubstring(`
the mismatched values were
    <string>: bar
        Expected
            <int>: 3
        to be >
            <int>: 5
    <string>: foo
        Expected
            <int>: 2
        to equal
            <int>: 3`))
		})

		It("reports missing keys and mismatched values together, sorted by key", func() {
			m := ContainMap(map[string]int{"z": 1, "foo": 2, "baz": 5, "y": 1, "bar": 0})
			Expect(m.Match(stringKeys)).Should(BeFalse())
			Expect(m.FailureMessage(stringKeys)).Should(HaveSuffix(`
the missing keys were
    <[]interface {} | len:2, cap:2>: [<string>"y", <string>"z"]
the mismatched values were
    <string>: bar
        Expected
            <int>: 3
        to equal
            <int>: 0
    <string>: baz
        Expected
            <int>: 4
        to equal
            <int>: 5`))
		})

		It("names the smallest matching actual key when a matcher key has a mismatched value", func() {
			m := ContainMap(map[any]int{HavePrefix("ba"): 9})
			Expect(m.Match(stringKeys)).Should(BeFalse())
			Expect(m.FailureMessage(stringKeys)).Should(MatchRegexp(`(?s)the mismatched values were\n    <\*matchers.HavePrefixMatcher \| 0x[0-9a-f]+>: [^\n]*\n        for key\n            <string>: bar\n        Expected\n            <int>: 3\n        to equal\n            <int>: 9$`))
		})

		It("orders matcher keys by their content, not their address", func() {
			m := ContainMap(map[any]int{HavePrefix("zz"): 1, HavePrefix("aa"): 1, HavePrefix("mm"): 1})
			for range 30 {
				Expect(m.FailureMessage(stringKeys)).Should(MatchRegexp(`(?s)Prefix: "aa".*Prefix: "mm".*Prefix: "zz"`))
			}
		})
	})

	Describe("NegatedFailureMessage", func() {
		It("says not to contain map", func() {
			actual := map[string]int{"foo": 2}
			m := ContainMap(map[string]int{"foo": 2})
			Expect(m.Match(actual)).Should(BeTrue())
			Expect(m.NegatedFailureMessage(actual)).Should(Equal(`Expected
    <map[string]int | len:1>: {"foo": 2}
not to contain map
    <map[string]int | len:1>: {"foo": 2}`))
		})
	})

	Describe("performance", func() {
		It("looks up plain keys directly rather than scanning actual", func() {
			actual := make(map[string]int, 50000)
			for i := range 50000 {
				actual[fmtKey(i)] = i
			}
			expected := make(map[string]int, 500)
			for i := range 500 {
				expected[fmtKey(i*100)] = i * 100
			}
			start := time.Now()
			Expect(actual).Should(ContainMap(expected))
			Expect(time.Since(start)).Should(BeNumerically("<", time.Second))
			GinkgoWriter.Printf("ContainMap of 500 entries in 50,000: %s\n", time.Since(start))
		})
	})
})

func fmtKey(i int) string {
	return fmt.Sprintf("key-%d", i)
}
