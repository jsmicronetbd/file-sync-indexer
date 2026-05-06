package path

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSanitizeString(t *testing.T) {
	var cases = [][]string{
		{"x\\|:?<>*\"abc", "x ---()'abc"},
		{"abc- ", "abc"},
		{"-a-test ?", "a-test"},
		{"path/to/file.pdf", "path-to-file.pdf"},
		{"3.13.24 Email from\\Synergy Settlements with updated lien amt_ Tammy Anderson.msg", "3.13.24 Email from-Synergy Settlements with updated lien amt_ Tammy Anderson.msg"},
	}

	for _, c := range cases {
		assert.Equal(t, c[1], SanitizeString(c[0]))
	}
}

func TestSanitizeSlice(t *testing.T) {
	type testCase struct {
		expected string
		argument []string
	}
	var cases = []testCase{
		{
			"unknown",
			[]string{"?"},
		},
		{
			"abc/a-test",
			[]string{"abc- ", "-a-test ?"},
		},
	}

	for _, c := range cases {
		assert.Equal(t, c.expected, SanitizeSlice(c.argument))
	}
}
