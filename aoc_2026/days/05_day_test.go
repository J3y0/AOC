package days

import "testing"

func Test_Day05_Part1(t *testing.T) {
	cases := []testCase{
		// {name: "example data", input: "", want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkPart(t, &Day05{}, 1, tc)
		})
	}
}

func Test_Day05_Part2(t *testing.T) {
	cases := []testCase{
		// {name: "example data", input: "", want: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkPart(t, &Day05{}, 2, tc)
		})
	}
}
