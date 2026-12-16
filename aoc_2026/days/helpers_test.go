package days

import "testing"

type testCase struct {
	name  string
	input string
	want  int
}

// checkPart parses tc.input into s, runs the given part and compares the result.
func checkPart(t *testing.T, s Solution, part int, tc testCase) {
	t.Helper()
	if err := s.Parse(tc.input); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	run := s.Part1
	if part == 2 {
		run = s.Part2
	}

	got, err := run()
	if err != nil {
		t.Fatalf("Part%d() error = %v", part, err)
	}
	if got != tc.want {
		t.Fatalf("got: %d, want: %d", got, tc.want)
	}
}
