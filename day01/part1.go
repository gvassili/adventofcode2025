package day01

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

func Part1(r io.Reader, w io.Writer) error {
	s := bufio.NewScanner(r)
	position, result := 50, 0
	for s.Scan() {
		n, err := strconv.Atoi(s.Text()[1:])
		if err != nil {
			return fmt.Errorf("strconv atoi: %w", err)
		}
		if s.Text()[0] == 'L' {
			n = -n
		}
		position += n
		if position%100 == 0 {
			result++
		}
	}
	if err := s.Err(); err != nil {
		return fmt.Errorf("bufio scanner: %w", err)
	}
	_, err := fmt.Fprint(w, result)
	return err
}
