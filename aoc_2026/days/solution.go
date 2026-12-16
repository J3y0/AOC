package days

import (
	"fmt"
	"strings"
	"time"
)

type Solution interface {
	Parse(input string) error
	Part1() (int, error)
	Part2() (int, error)
}

type Result struct {
	Part1, Part2         int
	Part1Time, Part2Time time.Duration
}

func RunSolution(s Solution, input string) (Result, error) {
	var (
		res Result
		err error
	)

	if err = s.Parse(strings.TrimSpace(input)); err != nil {
		return res, fmt.Errorf("failed to parse input: %w", err)
	}

	start := time.Now()
	if res.Part1, err = s.Part1(); err != nil {
		return res, fmt.Errorf("failed to run part1: %w", err)
	}
	res.Part1Time = time.Since(start)

	start = time.Now()
	if res.Part2, err = s.Part2(); err != nil {
		return res, fmt.Errorf("failed to run part2: %w", err)
	}
	res.Part2Time = time.Since(start)

	return res, nil
}
