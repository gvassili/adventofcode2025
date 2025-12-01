package day01

import (
	"bytes"
	"strings"
	"testing"
)

func TestPart2(t *testing.T) {
	input := `L68
L30
R48
L5
R60
L55
L1
L99
R14
L82`
	var buf bytes.Buffer
	Part2(strings.NewReader(input), &buf)
	if got := buf.String(); got != "6" {
		t.Errorf("Part2() = %q, want %q", got, "6")
	}
}
