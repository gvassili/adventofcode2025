package day01

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

func floorDiv(a, b int) int {
	if a >= 0 || a%b == 0 {
		return a / b
	}
	return a/b - 1
}

func Part2(r io.Reader, w io.Writer) error {
	s := bufio.NewScanner(r)
	position, result := 50, 0
	for s.Scan() {
		delta, err := strconv.Atoi(s.Text()[1:])
		if err != nil {
			return fmt.Errorf("strconv atoi: %w", err)
		}
		if s.Text()[0] == 'L' {
			delta = -delta
		}
		newPos := position + delta
		if delta > 0 {
			result += floorDiv(newPos, 100) - floorDiv(position, 100)
		} else {
			result += floorDiv(position-1, 100) - floorDiv(newPos-1, 100)
		}
		position = newPos
	}
	if err := s.Err(); err != nil {
		return fmt.Errorf("bufio scanner: %w", err)
	}
	_, err := fmt.Fprint(w, result)
	return err
}
