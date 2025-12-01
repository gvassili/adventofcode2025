package main

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/gvassili/adventofcode2025/day01"
)

type partFunc func(r io.Reader, w io.Writer) error

var days = map[string][2]partFunc{
	"day01": {day01.Part1, day01.Part2},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <day> [part]")
		fmt.Fprintln(os.Stderr, "examples:")
		fmt.Fprintln(os.Stderr, "  go run . day01      # run both parts")
		fmt.Fprintln(os.Stderr, "  go run . day01 1    # run part 1 only")
		fmt.Fprintln(os.Stderr, "  go run . day01 2    # run part 2 only")
		os.Exit(1)
	}

	dayArg := os.Args[1]
	partArg := ""
	if len(os.Args) >= 3 {
		partArg = os.Args[2]
	}

	parts, ok := days[dayArg]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown day: %q\n", dayArg)
		os.Exit(1)
	}

	switch partArg {
	case "1":
		if err := parts[0](os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "2":
		if err := parts[1](os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "":
		var buf bytes.Buffer
		tee := io.TeeReader(os.Stdin, &buf)
		fmt.Fprint(os.Stdout, "part 1: ")
		if err := parts[0](tee, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprint(os.Stdout, "part 2: ")
		if err := parts[1](&buf, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "invalid part: %q (must be 1 or 2)\n", partArg)
		os.Exit(1)
	}
}
