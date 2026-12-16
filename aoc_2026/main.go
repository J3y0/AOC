package main

import (
	"aoc_2026/colors"
	"errors"
	"fmt"
	"os"

	"github.com/alecthomas/kong"
)

func main() {
	parser, err := kong.New(
		&Cli{},
		kong.Description("Utility to run specified day solution of AoC 2026."),
	)
	if err != nil {
		panic(err)
	}

	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s%s: %s%s\n\n", colors.RED, parser.Model.Name, err, colors.RESET)
		var parseErr *kong.ParseError
		if errors.As(err, &parseErr) && parseErr.Context != nil {
			_ = parseErr.Context.PrintUsage(true)
		}
		return
	}

	if err := ctx.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s%s: %s%s\n", colors.RED, ctx.Model.Name, err, colors.RESET)
		return
	}
}
