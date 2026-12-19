/*
Package success provides Successfully, which unwraps the (value, error) pair a Go function returns and fails the test if the error is non-nil.

	foo := Successfully(Bar(42))

It is opt-in and meant to be dot-imported alongside Gomega:

	import (
		. "github.com/onsi/gomega"
		. "github.com/onsi/gomega/success"
	)

It lives in its own package so that dot-importing Gomega never brings a Successfully into scope that could collide with one of your own.

# Failures

A failure is reported through the global Gomega - the one configured with RegisterFailHandler - and is attributed to the line that called Successfully.  If your fail handler returns instead of panicking (Ginkgo's panics), Successfully returns the zero value of R.

# Eventually

Inside the callback of Eventually(func(g Gomega) { ... }) a failure from Successfully fails the spec instead of making Eventually try again, because Successfully uses the global Gomega and Go methods cannot have type parameters.   There, use g.Expect(err).NotTo(HaveOccurred()).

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
