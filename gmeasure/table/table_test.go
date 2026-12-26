package table_test

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/onsi/gomega/gmeasure/table"
)

var _ = Describe("Table", func() {
	DescribeTable("hyphenating words that are wider than MaxColWidth",
		func(content string, expected ...string) {
			t := table.NewTable()
			t.TableStyle.MaxTableWidth = 5
			t.TableStyle.MaxColWidth = 5
			t.AppendRow(table.R(table.C(content)))
			Expect(strings.Split(strings.TrimSuffix(t.Render(), "\n"), "\n")).To(Equal(expected))
		},
		Entry("a word that fits", "abcde", "abcde"),
		Entry("a word that needs one break", "abcdef", "abcd-", "ef   "),
		Entry("a word whose last part fills the column", "abcdefghi", "abcd-", "efghi"),
		Entry("a word that needs two breaks", "abcdefghij", "abcd-", "efgh-", "ij   "),
		Entry("multi-byte characters", "äöüßéèñ", "äöüß-", "éèñ  "),
		Entry("words around it", "ab cdefghi jk", "ab   ", "cdef-", "ghi  ", "jk   "),
	)
})
