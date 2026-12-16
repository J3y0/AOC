package days

import "testing"

func Test_Day02_Part1(t *testing.T) {
	cases := []testCase{
		{name: "detailed", input: "obbvb", want: 16},
		{name: "simple", input: "roygbv", want: 11},
		{name: "medium", input: "vbgyor", want: 30},
		{name: "one color", input: "vvvvvv", want: 35},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkPart(t, &Day02{}, 1, tc)
		})
	}
}

func Test_Day02_Part2(t *testing.T) {
	cases := []testCase{
		{name: "rybryb", input: "rybryb", want: 32},
		{name: "vrvbvg", input: "vrvbvg", want: 33},
		{name: "groovyyoyo", input: "groovyyoyo", want: 55},
		{name: "roygbvroygbvroygbv", input: "roygbvroygbvroygbv", want: 103},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkPart(t, &Day02{}, 2, tc)
		})
	}
}
