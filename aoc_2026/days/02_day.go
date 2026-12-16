package days

var _ Solution = (*Day02)(nil)

type Day02 struct {
	program []int
	counts  map[int]int
}

func (d *Day02) Parse(input string) error {
	d.program = make([]int, 0, len(input))
	d.counts = make(map[int]int)
	for _, r := range input {
		idx := 0
		switch r {
		case 'r':
			idx = 0
		case 'o':
			idx = 1
		case 'y':
			idx = 2
		case 'g':
			idx = 3
		case 'b':
			idx = 4
		case 'v':
			idx = 5
		default:
		}

		d.program = append(d.program, idx)
		d.counts[idx]++
	}
	return nil
}

func (d *Day02) Part1() (int, error) {
	cur, turns := 0, 0
	for _, c := range d.program {
		if c <= cur {
			turns++ // same or lower color: the dial passes red again
		}
		cur = c
	}
	return cur + 6*turns, nil
}

func (d *Day02) Part2() (int, error) {
	dist := 0
	cur := 0
	for i := 6; i > 0; i-- {
		idx := i % 6
		if d.counts[idx] == 0 {
			continue
		}

		dist += 6 * (d.counts[idx] - 1) // The last one is a color transition (r to v, v to b and so on)
		dist += (i-cur+5)%6 + 1         // Compute the color transition
		cur = idx
	}
	return dist, nil
}
