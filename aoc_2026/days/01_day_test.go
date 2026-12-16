package days

import "testing"

func day01ExampleData() string {
	return `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`
}

func Test_Day01_Part1(t *testing.T) {
	cases := []testCase{
		{name: "example data", input: day01ExampleData(), want: 186276},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkPart(t, &Day01{}, 1, tc)
		})
	}
}

func Test_Day01_Part2(t *testing.T) {
	cases := []testCase{
		{name: "example data", input: day01ExampleData(), want: 193050},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkPart(t, &Day01{}, 2, tc)
		})
	}
}
