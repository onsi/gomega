package internal_test

import (
	"errors"
	"fmt"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/internal"
)

func getGlobalDurationBundle() internal.DurationBundle {
	return Default.(*internal.Gomega).DurationBundle
}

func setGlobalDurationBundle(bundle internal.DurationBundle) {
	SetDefaultEventuallyTimeout(bundle.EventuallyTimeout)
	SetDefaultEventuallyPollingInterval(bundle.EventuallyPollingInterval)
	SetDefaultConsistentlyDuration(bundle.ConsistentlyDuration)
	SetDefaultConsistentlyPollingInterval(bundle.ConsistentlyPollingInterval)
	if bundle.EnforceDefaultTimeoutsWhenUsingContexts {
		EnforceDefaultTimeoutsWhenUsingContexts()
	} else {
		DisableDefaultTimeoutsWhenUsingContext()
	}
}

var thisFile = func() string {
	_, file, _, _ := runtime.Caller(0)
	return file
}()

func lineHere() int {
	_, _, line, _ := runtime.Caller(1)
	return line
}

func lineOffset(offset string) int {
	n, err := strconv.Atoi(strings.TrimPrefix(offset, "+"))
	if err != nil {
		panic(err)
	}
	return n
}

func indent(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = "    " + line
		}
	}
	return strings.Join(lines, "\n")
}

type helperRecordingT struct {
	helperCallers []string
	fatalf        []string
}

func (t *helperRecordingT) Helper() {
	pc, _, _, _ := runtime.Caller(1)
	t.helperCallers = append(t.helperCallers, runtime.FuncForPC(pc).Name())
}

func (t *helperRecordingT) Fatalf(format string, args ...any) {
	t.fatalf = append(t.fatalf, fmt.Sprintf(format, args...))
}

func expectPositive(n int) {
	ExpectWithOffset(1, n).To(BeNumerically(">", 0))
}

func gExpectPositive(g Gomega, n int) {
	g.ExpectWithOffset(1, n).To(BeNumerically(">", 0))
}

var _ = Describe("Gomega DSL", func() {
	var globalDurationBundle internal.DurationBundle

	BeforeEach(func() {
		globalDurationBundle = getGlobalDurationBundle()
	})

	AfterEach(func() {
		RegisterFailHandler(Fail)
		setGlobalDurationBundle(globalDurationBundle)
	})

	Describe("The Default, global, Gomega", func() {
		It("exists", func() {
			Ω(Default).ShouldNot(BeNil())
		})

		It("is wired up via the global DSL", func() {
			counter := 0
			Eventually(func() int {
				counter += 1
				return counter
			}).Should(Equal(5))
			Ω(counter).Should(Equal(5))
		})
	})

	Describe("NewGomega", func() {
		It("creates and configures a new Gomega, using the global duration bundle", func() {
			bundle := internal.DurationBundle{
				EventuallyTimeout:                       time.Minute,
				EventuallyPollingInterval:               2 * time.Minute,
				ConsistentlyDuration:                    3 * time.Minute,
				ConsistentlyPollingInterval:             4 * time.Minute,
				EnforceDefaultTimeoutsWhenUsingContexts: true,
			}
			setGlobalDurationBundle(bundle)

			var calledWith string
			g := NewGomega(func(message string, skip ...int) {
				calledWith = message
			})

			gAsStruct := g.(*internal.Gomega)
			Ω(gAsStruct.DurationBundle).Should(Equal(bundle))

			g.Ω(true).Should(BeFalse())
			Ω(calledWith).Should(Equal("Expected\n    <bool>: true\nto be false"))
		})
	})

	Describe("NewWithT", func() {
		It("creates and configure a new Gomega with the passed-in T, using the global duration bundle", func() {
			bundle := internal.DurationBundle{
				EventuallyTimeout:                       time.Minute,
				EventuallyPollingInterval:               2 * time.Minute,
				ConsistentlyDuration:                    3 * time.Minute,
				ConsistentlyPollingInterval:             4 * time.Minute,
				EnforceDefaultTimeoutsWhenUsingContexts: true,
			}
			setGlobalDurationBundle(bundle)

			fakeT := &FakeGomegaTestingT{}
			g := NewWithT(fakeT)

			Ω(g.DurationBundle).Should(Equal(bundle))

			g.Ω(true).Should(BeFalse())
			Ω(fakeT.CalledFatalf).Should(Equal("\nExpected\n    <bool>: true\nto be false"))
			Ω(fakeT.CalledHelper).Should(BeTrue())
		})
	})

	Describe("RegisterFailHandler", func() {
		It("overrides the global fail handler", func() {
			var calledWith string
			RegisterFailHandler(func(message string, skip ...int) {
				calledWith = message
			})

			Ω(true).Should(BeFalse())

			RegisterFailHandler(Fail)
			Ω(calledWith).Should(Equal("Expected\n    <bool>: true\nto be false"))
		})
	})

	Describe("RegisterTestingT", func() {
		It("overrides the global fail handler", func() {
			fakeT := &FakeGomegaTestingT{}
			RegisterTestingT(fakeT)

			Ω(true).Should(BeFalse())
			RegisterFailHandler(Fail)
			Ω(fakeT.CalledFatalf).Should(Equal("\nExpected\n    <bool>: true\nto be false"))
			Ω(fakeT.CalledHelper).Should(BeTrue())
		})
	})

	Describe("InterceptGomegaFailures", func() {
		Context("when no failures occur", func() {
			It("returns an empty array", func() {
				Expect(InterceptGomegaFailures(func() {
					Expect("hi").To(Equal("hi"))
				})).To(BeEmpty())
			})
		})

		Context("when failures occur", func() {
			It("does not stop execution and returns all the failures as strings", func() {
				Expect(InterceptGomegaFailures(func() {
					Expect("hi").To(Equal("bye"))
					Expect(3).To(Equal(2))
				})).To(Equal([]string{
					"Expected\n    <string>: hi\nto equal\n    <string>: bye",
					"Expected\n    <int>: 3\nto equal\n    <int>: 2",
				}))

			})
		})
	})

	Describe("InterceptGomegaFailure", func() {
		Context("when no failures occur", func() {
			It("returns nil", func() {
				Expect(InterceptGomegaFailure(func() {
					Expect("hi").To(Equal("hi"))
				})).To(BeNil())
			})
		})

		Context("when failures occur", func() {
			It("returns the first failure and stops execution", func() {
				gotThere := false
				Expect(InterceptGomegaFailure(func() {
					Expect("hi").To(Equal("bye"))
					gotThere = true
					Expect(3).To(Equal(2))
				})).To(Equal(errors.New("Expected\n    <string>: hi\nto equal\n    <string>: bye")))
				Expect(gotThere).To(BeFalse())
			})
		})

		Context("when the function panics", func() {
			It("panics", func() {
				Expect(func() {
					InterceptGomegaFailure(func() {
						panic("boom")
					})
				}).To(PanicWith("boom"))
			})
		})
	})

	Describe("VerifyAll", func() {
		var reported []string
		var reportedLock sync.Mutex
		var check Gomega

		BeforeEach(func() {
			check = NewGomega(Fail)
			reported = nil
			RegisterFailHandler(func(message string, callerSkip ...int) {
				skip := 0
				if len(callerSkip) > 0 {
					skip = callerSkip[0]
				}
				_, file, line, _ := runtime.Caller(skip + 1)
				reportedLock.Lock()
				defer reportedLock.Unlock()
				reported = append(reported, fmt.Sprintf("%s:%d\n%s", file, line, message))
			})
		})

		reportedFailures := func() []string {
			reportedLock.Lock()
			defer reportedLock.Unlock()
			return append([]string(nil), reported...)
		}

		expectedReport := func(header string, base int, entries ...string) string {
			check.Expect(len(entries) % 2).To(Equal(0))
			parts := []string{}
			for i := 0; i < len(entries); i += 2 {
				parts = append(parts, fmt.Sprintf("%s:%d\n%s", thisFile, base+lineOffset(entries[i]), indent(entries[i+1])))
			}
			return fmt.Sprintf("%s:%d\n%s\n\n%s", thisFile, base, header, strings.Join(parts, "\n\n"))
		}

		equalFailure := func(actual, expected int) string {
			return fmt.Sprintf("Expected\n    <int>: %d\nto equal\n    <int>: %d", actual, expected)
		}

		assertionsThatShouldRunTwoFail := func(callSite int) {
			check.Expect(reportedFailures()).To(HaveLen(1))
			check.Expect(reportedFailures()[0]).To(Equal(expectedReport("VerifyAll: 2 assertions failed", callSite,
				"+1", equalFailure(1, 2),
				"+3", equalFailure(3, 4),
			)))
		}

		Describe("with a func()", func() {
			It("runs every assertion and reports one failure listing them all, located at the call to VerifyAll", func() {
				ran := 0
				callSite := lineHere() + 1
				VerifyAll(func() {
					Expect(1).To(Equal(2))
					Expect(3).To(Equal(3))
					Expect(3).To(Equal(4))
					check.Expect(reportedFailures()).To(BeEmpty())
					ran++
				})
				check.Expect(ran).To(Equal(1))
				assertionsThatShouldRunTwoFail(callSite)
			})

			It("says 'assertion' when only one failed", func() {
				callSite := lineHere() + 1
				VerifyAll(func() {
					Expect(1).To(Equal(1))
					Expect(1).To(Equal(2))
				})
				check.Expect(reportedFailures()).To(Equal([]string{
					expectedReport("VerifyAll: 1 assertion failed", callSite, "+2", equalFailure(1, 2)),
				}))
			})

			It("reports nothing when every assertion passes", func() {
				VerifyAll(func() {
					Expect(1).To(Equal(1))
					Expect("a").To(Equal("a"))
				})
				check.Expect(reportedFailures()).To(BeEmpty())
			})

			It("accepts a named func type", func() {
				type assertionFunc func()
				callSite := lineHere() + 1
				VerifyAll(assertionFunc(func() {
					Expect(1).To(Equal(2))
				}))
				check.Expect(reportedFailures()).To(Equal([]string{
					expectedReport("VerifyAll: 1 assertion failed", callSite, "+1", equalFailure(1, 2)),
				}))
			})

			It("restores the global fail handler", func() {
				VerifyAll(func() {
					Expect(1).To(Equal(2))
				})
				check.Expect(reportedFailures()).To(HaveLen(1))

				line := lineHere() + 1
				Expect(3).To(Equal(4))
				check.Expect(reportedFailures()).To(HaveLen(2))
				check.Expect(reportedFailures()[1]).To(Equal(fmt.Sprintf("%s:%d\n%s", thisFile, line, equalFailure(3, 4))))
			})

			It("lets an inner VerifyAll report into an outer one as a single failure", func() {
				callSite := lineHere() + 1
				VerifyAll(func() {
					VerifyAll(func() {
						Expect(1).To(Equal(2))
						Expect(3).To(Equal(4))
					})
				})
				check.Expect(reportedFailures()).To(HaveLen(1))
				check.Expect(reportedFailures()[0]).To(ContainSubstring("VerifyAll: 1 assertion failed"))
				check.Expect(reportedFailures()[0]).To(ContainSubstring("VerifyAll: 2 assertions failed"))
				check.Expect(reportedFailures()[0]).To(HavePrefix(fmt.Sprintf("%s:%d\n", thisFile, callSite)))
			})

			Context("when the function panics", func() {
				It("reports the failures recorded so far and then panics with the original value, restoring the handler", func() {
					var recovered any
					var reportedWhenRecovered []string
					var callSite int
					func() {
						defer func() {
							recovered = recover()
							reportedWhenRecovered = reportedFailures()
						}()
						callSite = lineHere() + 1
						VerifyAll(func() {
							Expect(1).To(Equal(2))
							panic("boom")
						})
					}()
					check.Expect(recovered).To(Equal("boom"))
					check.Expect(reportedWhenRecovered).To(HaveLen(1))
					check.Expect(reportedWhenRecovered[0]).To(Equal(expectedReport("VerifyAll: 1 assertion failed, then the function panicked", callSite, "+1", equalFailure(1, 2)) +
						"\n\nThe function panicked with: boom"))

					Expect(3).To(Equal(3))
					check.Expect(reportedFailures()).To(HaveLen(1))
					Expect(3).To(Equal(4))
					check.Expect(reportedFailures()).To(HaveLen(2))
				})

				It("lets the original panic through, reporting nothing, if nothing failed first", func() {
					check.Expect(func() {
						VerifyAll(func() {
							Expect(1).To(Equal(1))
							panic("boom")
						})
					}).To(PanicWith("boom"))
					check.Expect(reportedFailures()).To(BeEmpty())

					Expect(3).To(Equal(4))
					check.Expect(reportedFailures()).To(HaveLen(1))
				})

				It("raises the fail handler's own panic instead, if it panics as Ginkgo's does", func() {
					RegisterFailHandler(func(message string, callerSkip ...int) {
						panic("handler stops execution")
					})
					check.Expect(func() {
						VerifyAll(func() {
							Expect(1).To(Equal(2))
							panic("boom")
						})
					}).To(PanicWith("handler stops execution"))
				})
			})

			It("attributes an assertion made in a helper with ExpectWithOffset to the helper's caller", func() {
				callSite := lineHere() + 1
				VerifyAll(func() {
					expectPositive(1)
					expectPositive(-1)
					expectPositive(-2)
				})
				check.Expect(reportedFailures()).To(HaveLen(1))
				check.Expect(reportedFailures()[0]).To(HavePrefix(expectedReport("VerifyAll: 2 assertions failed", callSite,
					"+2", "Expected\n    <int>: -1\nto be >\n    <int>: 0",
					"+3", "Expected\n    <int>: -2\nto be >\n    <int>: 0",
				)))
			})

			It("goes through the testing T's Helper so the failure is not located inside Gomega", func() {
				fakeT := &helperRecordingT{}
				RegisterTestingT(fakeT)
				VerifyAll(func() {
					Expect(1).To(Equal(2))
				})
				check.Expect(fakeT.fatalf).To(HaveLen(1))
				check.Expect(fakeT.fatalf[0]).To(ContainSubstring("VerifyAll: 1 assertion failed"))
				check.Expect(fakeT.helperCallers).To(ContainElement("github.com/onsi/gomega.VerifyAll"))
			})

			It("reports the failures recorded so far when the goroutine exits without returning or panicking", func() {
				done := make(chan struct{})
				go func() {
					defer GinkgoRecover()
					defer close(done)
					VerifyAll(func() {
						Expect(1).To(Equal(2))
						runtime.Goexit()
					})
				}()
				check.Eventually(done).Should(BeClosed())
				check.Expect(reportedFailures()).To(HaveLen(1))
				check.Expect(reportedFailures()[0]).To(ContainSubstring("VerifyAll: 1 assertion failed\n"))
				check.Expect(reportedFailures()[0]).To(ContainSubstring(indent(equalFailure(1, 2))))

				Expect(3).To(Equal(4))
				check.Expect(reportedFailures()).To(HaveLen(2))
			})

			It("says nothing when the goroutine exits without anything having failed", func() {
				done := make(chan struct{})
				go func() {
					defer GinkgoRecover()
					defer close(done)
					VerifyAll(func() {
						Expect(1).To(Equal(1))
						runtime.Goexit()
					})
				}()
				check.Eventually(done).Should(BeClosed())
				check.Expect(reportedFailures()).To(BeEmpty())
			})

			It("panics as Expect does when no fail handler is registered", func() {
				var recovered any
				func() {
					defer func() { recovered = recover() }()
					RegisterFailHandler(nil)
					VerifyAll(func() {})
				}()
				RegisterFailHandler(Fail)
				check.Expect(recovered).To(ContainSubstring("haven't registered Gomega's fail handler"))
			})
		})

		Describe("with a func(g Gomega)", func() {
			It("runs every assertion and reports one failure listing them all, located at the call to VerifyAll", func() {
				ran := 0
				callSite := lineHere() + 1
				VerifyAll(func(g Gomega) {
					g.Expect(1).To(Equal(2))
					g.Ω(3).Should(Equal(3))
					g.Expect(3).To(Equal(4))
					check.Expect(reportedFailures()).To(BeEmpty())
					ran++
				})
				check.Expect(ran).To(Equal(1))
				assertionsThatShouldRunTwoFail(callSite)
			})

			It("reports nothing when every assertion passes", func() {
				VerifyAll(func(g Gomega) {
					g.Expect(1).To(Equal(1))
					g.Eventually(func() int { return 2 }).Should(Equal(2))
				})
				check.Expect(reportedFailures()).To(BeEmpty())
			})

			It("records failed Eventually and Consistently assertions at the line that made them", func() {
				callSite := lineHere() + 1
				VerifyAll(func(g Gomega) {
					g.Eventually(func() int { return 1 }).WithTimeout(10 * time.Millisecond).WithPolling(time.Millisecond).Should(Equal(2))
					g.Consistently(func() int { return 1 }).WithTimeout(10 * time.Millisecond).WithPolling(time.Millisecond).Should(Equal(3))
				})
				check.Expect(reportedFailures()).To(HaveLen(1))
				report := reportedFailures()[0]
				check.Expect(report).To(HavePrefix(fmt.Sprintf("%s:%d\nVerifyAll: 2 assertions failed\n\n", thisFile, callSite)))
				check.Expect(report).To(MatchRegexp(fmt.Sprintf(`\n\n%s:%d\n    Timed out after [\d.]+s\.\n    Expected\n        <int>: 1\n    to equal\n        <int>: 2`, regexp.QuoteMeta(thisFile), callSite+1)))
				check.Expect(report).To(MatchRegexp(fmt.Sprintf(`\n\n%s:%d\n    Failed after [\d.]+s\.\n    Expected\n        <int>: 1\n    to equal\n        <int>: 3`, regexp.QuoteMeta(thisFile), callSite+2)))
			})

			It("records every failure when g is used from goroutines the function starts", func() {
				const workers = 8
				callSite := lineHere() + 1
				VerifyAll(func(g Gomega) {
					var wg sync.WaitGroup
					for i := 0; i < workers; i++ {
						wg.Add(1)
						go func() {
							defer GinkgoRecover()
							defer wg.Done()
							g.Expect(i).To(Equal(-1))
						}()
					}
					wg.Wait()
				})
				check.Expect(reportedFailures()).To(HaveLen(1))
				report := reportedFailures()[0]
				check.Expect(report).To(HavePrefix(fmt.Sprintf("%s:%d\nVerifyAll: %d assertions failed\n\n", thisFile, callSite, workers)))
				for i := 0; i < workers; i++ {
					check.Expect(report).To(ContainSubstring(fmt.Sprintf("<int>: %d\n    to equal\n        <int>: -1", i)))
				}
			})

			It("does not touch the global fail handler", func() {
				VerifyAll(func(g Gomega) {
					g.Expect(1).To(Equal(2))
					Expect(3).To(Equal(4))
					check.Expect(reportedFailures()).To(HaveLen(1))
					check.Expect(reportedFailures()[0]).To(HavePrefix(thisFile))
					check.Expect(reportedFailures()[0]).To(ContainSubstring(equalFailure(3, 4)))
				})
				check.Expect(reportedFailures()).To(HaveLen(2))
				check.Expect(reportedFailures()[1]).To(ContainSubstring("VerifyAll: 1 assertion failed"))
			})

			It("attributes an assertion made in a helper with ExpectWithOffset to the helper's caller", func() {
				callSite := lineHere() + 1
				VerifyAll(func(g Gomega) {
					gExpectPositive(g, 1)
					gExpectPositive(g, -1)
				})
				check.Expect(reportedFailures()).To(HaveLen(1))
				check.Expect(reportedFailures()[0]).To(Equal(expectedReport("VerifyAll: 1 assertion failed", callSite,
					"+2", "Expected\n    <int>: -1\nto be >\n    <int>: 0",
				)))
			})

			It("reports the failures recorded so far and then panics with the original value", func() {
				var recovered any
				var reportedWhenRecovered []string
				var callSite int
				func() {
					defer func() {
						recovered = recover()
						reportedWhenRecovered = reportedFailures()
					}()
					callSite = lineHere() + 1
					VerifyAll(func(g Gomega) {
						g.Expect(1).To(Equal(2))
						panic(errors.New("boom"))
					})
				}()
				check.Expect(recovered).To(MatchError("boom"))
				check.Expect(reportedWhenRecovered).To(HaveLen(1))
				check.Expect(reportedWhenRecovered[0]).To(HavePrefix(expectedReport("VerifyAll: 1 assertion failed, then the function panicked", callSite, "+1", equalFailure(1, 2))))
				check.Expect(reportedWhenRecovered[0]).To(ContainSubstring("The function panicked with: boom"))
			})

			It("can be run from many goroutines at once, each reporting only its own failures", func() {
				const workers = 8
				start := make(chan struct{})
				var wg sync.WaitGroup
				for i := 0; i < workers; i++ {
					name := fmt.Sprintf("worker-%d", i)
					failing := i%3 + 1
					wg.Add(1)
					go func() {
						defer GinkgoRecover()
						defer wg.Done()
						<-start
						VerifyAll(func(g Gomega) {
							for j := 0; j < failing; j++ {
								time.Sleep(time.Millisecond)
								g.Expect(name).To(Equal("someone else"))
							}
						})
					}()
				}
				close(start)
				wg.Wait()

				all := reportedFailures()
				check.Expect(all).To(HaveLen(workers))
				for i := 0; i < workers; i++ {
					name := fmt.Sprintf("worker-%d", i)
					failing := i%3 + 1
					var mine []string
					for _, report := range all {
						if strings.Contains(report, name) {
							mine = append(mine, report)
						}
					}
					check.Expect(mine).To(HaveLen(1), name)
					check.Expect(strings.Count(mine[0], "<string>: "+name)).To(Equal(failing), name)
					check.Expect(strings.Count(mine[0], "<string>: worker-")).To(Equal(failing), name)
				}
			})
		})

		DescribeTable("being passed something else",
			func(argument any, described string) {
				callSite := lineHere() + 1
				check.Expect(func() { VerifyAll(argument) }).NotTo(Panic())
				check.Expect(reportedFailures()).To(Equal([]string{
					fmt.Sprintf("%s:%d\nVerifyAll must be passed a func() or a func(g Gomega) that returns nothing, but was passed %s", thisFile, callSite, described),
				}))
			},
			Entry("nil", nil, "nil"),
			Entry("a nil func", (func())(nil), "a nil func()"),
			Entry("a nil func taking a Gomega", (func(Gomega))(nil), "a nil func(types.Gomega)"),
			Entry("a number", 3, "a value of type int"),
			Entry("a string", "func() {}", "a value of type string"),
			Entry("a struct", struct{ F func() }{func() {}}, "a value of type struct { F func() }"),
			Entry("a func with a return value", func() int { return 1 }, "a value of type func() int"),
			Entry("a func taking a Gomega and returning an error", func(g Gomega) error { return nil }, "a value of type func(types.Gomega) error"),
			Entry("a func taking other parameters", func(x int) {}, "a value of type func(int)"),
			Entry("a func taking a Gomega and something else", func(g Gomega, x int) {}, "a value of type func(types.Gomega, int)"),
			Entry("a func taking a concrete Gomega", func(g *internal.Gomega) {}, "a value of type func(*internal.Gomega)"),
			Entry("a variadic func", func(gs ...Gomega) {}, "a value of type func(...types.Gomega)"),
		)

		It("does not run a function it rejects", func() {
			ran := false
			VerifyAll(func(x int) { ran = true })
			check.Expect(ran).To(BeFalse())
		})
	})

	Context("Making an assertion without a registered fail handler", func() {
		It("should panic", func() {
			defer func() {
				e := recover()
				RegisterFailHandler(Fail)
				if e == nil {
					Fail("expected a panic to have occurred")
				}
			}()

			RegisterFailHandler(nil)
			Expect(true).Should(BeTrue())
		})
	})

	Describe("specifying default durations globally", func() {
		It("should update the durations on the Default gomega", func() {
			bundle := internal.DurationBundle{
				EventuallyTimeout:                       time.Minute,
				EventuallyPollingInterval:               2 * time.Minute,
				ConsistentlyDuration:                    3 * time.Minute,
				ConsistentlyPollingInterval:             4 * time.Minute,
				EnforceDefaultTimeoutsWhenUsingContexts: true,
			}

			SetDefaultEventuallyTimeout(bundle.EventuallyTimeout)
			SetDefaultEventuallyPollingInterval(bundle.EventuallyPollingInterval)
			SetDefaultConsistentlyDuration(bundle.ConsistentlyDuration)
			SetDefaultConsistentlyPollingInterval(bundle.ConsistentlyPollingInterval)
			EnforceDefaultTimeoutsWhenUsingContexts()

			Ω(Default.(*internal.Gomega).DurationBundle).Should(Equal(bundle))
		})
	})

	Describe("Offsets", func() {
		AfterEach(func() {
			RegisterFailHandler(Fail)
		})

		It("computes the correct offsets", func() {
			doubleNested := func(eventually bool) {
				func() {
					if eventually {
						Eventually(true, "10ms", "5ms").WithOffset(2).Should(BeFalse())
					} else {
						Expect(true).WithOffset(2).To(BeFalse())
					}
				}()
			}

			reportedFile, reportedLine := "", 0
			captureLocation := func(message string, skip ...int) {
				_, reportedFile, reportedLine, _ = runtime.Caller(skip[0] + 1)
			}

			_, thisFile, anchorLine, _ := runtime.Caller(0)   // 0
			RegisterFailHandler(captureLocation)              // 1
			Expect(true).To(BeFalse())                        // *2*
			RegisterFailHandler(Fail)                         // 3
			Ω(reportedFile).Should(Equal(thisFile))           // 4
			Ω(reportedLine - anchorLine).Should(Equal(2))     // 5
			RegisterFailHandler(captureLocation)              // 6
			doubleNested(false)                               // *7*
			RegisterFailHandler(Fail)                         // 8
			Ω(reportedFile).Should(Equal(thisFile))           // 9
			Ω(reportedLine - anchorLine).Should(Equal(7))     // 10
			RegisterFailHandler(captureLocation)              // 11
			Eventually(true, "10ms", "5ms").Should(BeFalse()) // *12*
			RegisterFailHandler(Fail)                         // 13
			Ω(reportedFile).Should(Equal(thisFile))           // 14
			Ω(reportedLine - anchorLine).Should(Equal(12))    // 15
			RegisterFailHandler(captureLocation)              // 16
			doubleNested(true)                                // *17*
			RegisterFailHandler(Fail)                         // 18
			Ω(reportedFile).Should(Equal(thisFile))           // 19
			Ω(reportedLine - anchorLine).Should(Equal(17))    // 20
		})
	})
})
