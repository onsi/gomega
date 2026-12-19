package gexec_test

import (
	"os/exec"
	"time"

	. "github.com/onsi/gomega/gexec"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type NeverExits struct{}

func (e NeverExits) ExitCode() int {
	return -1
}

var _ = Describe("ExitMatcher", func() {
	var command *exec.Cmd
	var session *Session

	BeforeEach(func() {
		fireflyPath, err := Build("./_fixture/firefly")
		Expect(err).ShouldNot(HaveOccurred())

		command = exec.Command(fireflyPath, "0")
		session, err = Start(command, nil, nil)
		Expect(err).ShouldNot(HaveOccurred())
	})

	Describe("when passed something that is an Exiter", func() {
		It("should act normally", func() {
			failures := InterceptGomegaFailures(func() {
				Expect(NeverExits{}).Should(Exit())
			})

			Expect(failures[0]).Should(ContainSubstring("Expected process to exit.  It did not."))
		})
	})

	Describe("when passed something that is not an Exiter", func() {
		It("should error", func() {
			failures := InterceptGomegaFailures(func() {
				Expect("aardvark").Should(Exit())
			})

			Expect(failures[0]).Should(ContainSubstring("Exit must be passed a gexec.Exiter"))
		})
	})

	Describe("when passed a nil *gexec.Session", func() {
		var nilSession *Session

		It("should error", func() {
			failures := InterceptGomegaFailures(func() {
				Expect(nilSession).Should(Exit())
			})
			Expect(failures).To(HaveLen(1))
			Expect(failures[0]).To(Equal("Exit must be passed a gexec.Exiter (Missing method ExitCode() int) Got:\n    <*gexec.Session | 0x0>: nil"))
		})

		It("should error with a negated matcher", func() {
			failures := InterceptGomegaFailures(func() {
				Expect(nilSession).ShouldNot(Exit(0))
			})
			Expect(failures).To(HaveLen(1))
			Expect(failures[0]).To(ContainSubstring("Exit must be passed a gexec.Exiter"))
		})

		It("should error from an Eventually, rather than panic, when it is not polling a function", func() {
			failures := InterceptGomegaFailures(func() {
				Eventually(nilSession).WithTimeout(50 * time.Millisecond).Should(Exit())
			})
			Expect(failures).To(HaveLen(1))
			Expect(failures[0]).To(ContainSubstring("Exit must be passed a gexec.Exiter"))
		})

		It("should keep polling a function until it returns a session", func() {
			polls := 0
			Eventually(func() *Session {
				polls++
				if polls < 3 {
					return nil
				}
				return session
			}).Should(Exit(0))
			Expect(polls).To(BeNumerically(">=", 3))
		})
	})

	Context("with no exit code", func() {
		It("should say the right things when it fails", func() {
			Expect(session).ShouldNot(Exit())

			failures := InterceptGomegaFailures(func() {
				Expect(session).Should(Exit())
			})

			Expect(failures[0]).Should(ContainSubstring("Expected process to exit.  It did not."))

			Eventually(session).Should(Exit())

			Expect(session).Should(Exit())

			failures = InterceptGomegaFailures(func() {
				Expect(session).ShouldNot(Exit())
			})

			Expect(failures[0]).Should(ContainSubstring("Expected process not to exit.  It did."))
		})
	})

	Context("with an exit code", func() {
		It("should say the right things when it fails", func() {
			Expect(session).ShouldNot(Exit(0))
			Expect(session).ShouldNot(Exit(1))

			failures := InterceptGomegaFailures(func() {
				Expect(session).Should(Exit(0))
			})

			Expect(failures[0]).Should(ContainSubstring("Expected process to exit.  It did not."))

			Eventually(session).Should(Exit(0))

			Expect(session).Should(Exit(0))

			failures = InterceptGomegaFailures(func() {
				Expect(session).Should(Exit(1))
			})

			Expect(failures[0]).Should(ContainSubstring("to match exit code:"))

			Expect(session).ShouldNot(Exit(1))

			failures = InterceptGomegaFailures(func() {
				Expect(session).ShouldNot(Exit(0))
			})

			Expect(failures[0]).Should(ContainSubstring("not to match exit code:"))
		})
	})

	Describe("bailing out early", func() {
		It("should bail out early once the process exits", func() {
			failures := InterceptGomegaFailures(func() {
				Eventually(session).Should(Exit(1))
			})
			Expect(failures).Should(ConsistOf(ContainSubstring("No future change is possible.")))
			Expect(session).Should(Exit(0))
		})
	})
})
