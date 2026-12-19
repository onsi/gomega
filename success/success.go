/*
Package success provides Successfully and SuccessfullyFetch(...).In(g), which unwrap the (value, error) pair a Go function returns and fail the test if the error is non-nil.

	foo := Successfully(Bar(42))
	foo := SuccessfullyFetch(Bar(42)).In(g)

It is opt-in and meant to be dot-imported alongside Gomega:

	import (
		. "github.com/onsi/gomega"
		. "github.com/onsi/gomega/success"
	)

It lives in its own package so that dot-importing Gomega never brings a Successfully into scope that could collide with one of your own.

# Failures

A failure is reported through the global Gomega - the one configured with RegisterFailHandler - and is attributed to the line that called Successfully.  If your fail handler returns instead of panicking (Ginkgo's panics), Successfully returns the zero value of R.

# Eventually

Successfully uses the global Gomega, so inside Eventually(func(g Gomega) { ... }) a failure from it fails the spec instead of making Eventually try again.  Use SuccessfullyFetch(...).In(g) there:

	Eventually(func(g Gomega) {
		foo := SuccessfullyFetch(Bar(42)).In(g)
		g.Expect(foo.Name).To(Equal("bar"))
	}).Should(Succeed())

A failure goes through g, which stops the callback and makes Eventually try again until the error clears or it times out.

# Other arities

Successfully takes exactly one value and an error.  A variant for another shape is three lines of your own:

	func Successfully2[A, B any](a A, b B, err error) (A, B) {
		Expect(err).WithOffset(1).NotTo(HaveOccurred())
		return a, b
	}
*/
package success

import . "github.com/onsi/gomega"

// Successfully returns v if err is nil.  Otherwise it fails through the global Gomega, at the line that called
// Successfully, and returns the zero value of R once the fail handler returns.
func Successfully[R any](v R, err error) R {
	if err != nil {
		Expect(err).WithOffset(1).NotTo(HaveOccurred())
		var zero R
		return zero
	}
	return v
}

// SuccessfullyFetched holds the (value, error) pair SuccessfullyFetch was given, until In says which Gomega reports the error.
type SuccessfullyFetched[R any] struct {
	v   R
	err error
}

// SuccessfullyFetch captures the (value, error) pair a function returns, to be unwrapped through a Gomega by In:
//
//	foo := SuccessfullyFetch(Bar(42)).In(g)
func SuccessfullyFetch[R any](v R, err error) SuccessfullyFetched[R] {
	return SuccessfullyFetched[R]{v: v, err: err}
}

// In returns the value if the error is nil.  Otherwise it fails through g, at the line that called In, and returns the
// zero value of R once g's fail handler returns.  Pass the g that Eventually(func(g Gomega) { ... }) hands its callback
// and the failure makes Eventually try again.
func (r SuccessfullyFetched[R]) In(g Gomega) R {
	if r.err != nil {
		g.Expect(r.err).WithOffset(1).NotTo(HaveOccurred())
		var zero R
		return zero
	}
	return r.v
}
