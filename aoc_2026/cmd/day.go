package cmd

import (
	"aoc_2026/colors"
	"aoc_2026/days"
	"fmt"
	"os"
)

type DayCmd struct {
	Number int    `arg:"" help:"day number" required:"true"`
	Input  string `short:"i" type:"path" help:"input file for selected day (default: input/<NN>_day.txt)"`
}

func (d *DayCmd) Validate() error {
	if d.Number < 1 || d.Number > 12 {
		return fmt.Errorf("out of range expected range [1 - 12] but given: %d", d.Number)
	}
	return nil
}

func (d *DayCmd) Run() error {
	var s days.Solution
	switch d.Number {
	case 1:
		s = &days.Day01{}
	default:
		return fmt.Errorf("day %d not implemented yet", d.Number)
	}

	fmt.Printf("%s+------------+%s\n", colors.YELLOW, colors.RESET)
	fmt.Printf("%s%s    Day %02d%s\n", colors.BOLD, colors.YELLOW, d.Number, colors.RESET)
	fmt.Printf("%s+------------+%s\n", colors.YELLOW, colors.RESET)
	fmt.Println()

	filepath := fmt.Sprintf("input/%02d_day.txt", d.Number)
	if d.Input != "" {
		filepath = d.Input
	}
	bs, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("failed to read input file: %s", filepath)
	}

	res, err := days.RunSolution(s, string(bs))
	if err != nil {
		return err
	}

	fmt.Printf("%sPart 1: %s%d%s\n", colors.BLUE, colors.BOLD, res.Part1, colors.RESET)
	fmt.Printf("Time 1: %v\n", res.Part1Time)
	fmt.Printf("%sPart 2: %s%d%s\n", colors.BLUE, colors.BOLD, res.Part2, colors.RESET)
	fmt.Printf("Time 2: %v\n", res.Part2Time)

	return nil
}
