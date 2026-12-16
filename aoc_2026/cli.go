package main

import (
	"aoc_2026/cmd"
)

type Cli struct {
	Day cmd.DayCmd `cmd:"" help:"run specified day's solution"`
}
