package day01

import (
	"bytes"
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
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
	Part1(strings.NewReader(input), &buf)
	if got := buf.String(); got != "3" {
		t.Errorf("Part1() = %q, want %q", got, "3")
	}
}
