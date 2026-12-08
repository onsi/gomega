package gexec_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"

	"testing"
	"time"
)

func TestGexec(t *testing.T) {
	AfterSuite(func() {
		gexec.CleanupBuildArtifacts()
	})

	// gexec specs wait on real child processes, whose startup and exit can take well over a second
	// even at low parallelism, so give Eventually more headroom than the 1s default.
	SetDefaultEventuallyTimeout(5 * time.Second)
	RegisterFailHandler(Fail)
	RunSpecs(t, "Gexec Suite")
}
