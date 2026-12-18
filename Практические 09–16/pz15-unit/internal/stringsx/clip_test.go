package stringsx

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestClip(t *testing.T) {
	for _, c := range []struct {
		name, value string
		limit       int
		want        string
	}{
		{"empty", "", 3, ""}, {"zero", "abc", 0, ""}, {"negative", "abc", -1, ""},
		{"exact", "abc", 3, "abc"}, {"oversize", "abc", 4, "abc"}, {"unicode", "ёжик", 2, "ёж"},
	} {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, Clip(c.value, c.limit)) })
	}
}
