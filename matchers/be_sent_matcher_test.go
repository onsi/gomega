package matchers_test

import (
	"time"
	"unsafe"

	. "github.com/onsi/gomega/matchers"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("BeSent", func() {
	When("passed a channel and a matching type", func() {
		When("the channel is ready to receive", func() {
			It("should succeed and send the value down the channel", func() {
				c := make(chan string)
				d := make(chan string)
				go func() {
					val := <-c
					d <- val
				}()

				time.Sleep(10 * time.Millisecond)

				Expect(c).Should(BeSent("foo"))
				Eventually(d).Should(Receive(Equal("foo")))
			})

			It("should succeed (with a buffered channel)", func() {
				c := make(chan string, 1)
				Expect(c).Should(BeSent("foo"))
				Expect(<-c).Should(Equal("foo"))
			})
		})

		When("the channel is not ready to receive", func() {
			It("should fail and not send down the channel", func() {
				c := make(chan string)
				Expect(c).ShouldNot(BeSent("foo"))
				Consistently(c).ShouldNot(Receive())
			})
		})

		When("the channel is eventually ready to receive", func() {
			It("should succeed", func() {
				c := make(chan string)
				d := make(chan string)
				go func() {
					time.Sleep(30 * time.Millisecond)
					val := <-c
					d <- val
				}()

				Eventually(c).Should(BeSent("foo"))
				Eventually(d).Should(Receive(Equal("foo")))
			})
		})

		When("the channel is closed", func() {
			It("should error", func() {
				c := make(chan string)
				close(c)
				success, err := (&BeSentMatcher{Arg: "foo"}).Match(c)
				Expect(success).Should(BeFalse())
				Expect(err).Should(HaveOccurred())
			})

			It("should short-circuit Eventually", func() {
				c := make(chan string)
				close(c)

				t := time.Now()
				failures := InterceptGomegaFailures(func() {
					Eventually(c, 10.0).Should(BeSent("foo"))
				})
				Expect(failures).Should(HaveLen(1))
				Expect(time.Since(t)).Should(BeNumerically("<", time.Second))
			})
		})
	})

	When("passed a channel and a non-matching type", func() {
		It("should error", func() {
			success, err := (&BeSentMatcher{Arg: "foo"}).Match(make(chan int, 1))
			Expect(success).Should(BeFalse())
			Expect(err).Should(HaveOccurred())
		})
	})

	When("passed nil", func() {
		It("should send nil to channels with nillable element types", func() {
			cPtr := make(chan *int, 1)
			Expect(cPtr).Should(BeSent(nil))
			Expect(<-cPtr).Should(BeNil())

			cErr := make(chan error, 1)
			Expect(cErr).Should(BeSent(nil))
			Expect(<-cErr).Should(BeNil())

			cAny := make(chan any, 1)
			Expect(cAny).Should(BeSent(nil))
			Expect(<-cAny).Should(BeNil())

			cSlice := make(chan []byte, 1)
			Expect(cSlice).Should(BeSent(nil))
			Expect(<-cSlice).Should(BeNil())

			cMap := make(chan map[string]int, 1)
			Expect(cMap).Should(BeSent(nil))
			Expect(<-cMap).Should(BeNil())

			cFunc := make(chan func(), 1)
			Expect(cFunc).Should(BeSent(nil))
			Expect(<-cFunc).Should(BeNil())

			cChan := make(chan chan int, 1)
			Expect(cChan).Should(BeSent(nil))
			Expect(<-cChan).Should(BeNil())

			cUnsafe := make(chan unsafe.Pointer, 1)
			Expect(cUnsafe).Should(BeSent(nil))
			Expect(<-cUnsafe).Should(BeZero())
		})

		It("should error for channels with non-nillable element types", func() {
			success, err := (&BeSentMatcher{Arg: nil}).Match(make(chan int, 1))
			Expect(success).Should(BeFalse())
			Expect(err).Should(HaveOccurred())
			Expect(err.Error()).Should(ContainSubstring("The types don't match."))

			success, err = (&BeSentMatcher{Arg: nil}).Match(make(chan struct{}, 1))
			Expect(success).Should(BeFalse())
			Expect(err).Should(HaveOccurred())
		})
	})

	When("passed a receive-only channel", func() {
		It("should error", func() {
			var c <-chan string
			c = make(chan string, 1)
			success, err := (&BeSentMatcher{Arg: "foo"}).Match(c)
			Expect(success).Should(BeFalse())
			Expect(err).Should(HaveOccurred())
		})
	})

	When("passed a nonchannel", func() {
		It("should error", func() {
			success, err := (&BeSentMatcher{Arg: "foo"}).Match("bar")
			Expect(success).Should(BeFalse())
			Expect(err).Should(HaveOccurred())
		})
	})
})
