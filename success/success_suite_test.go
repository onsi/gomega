package success_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestSuccess(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Success Suite")
}
