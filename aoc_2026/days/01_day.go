package days

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

var _ Solution = (*Day01)(nil)

type Day01 struct {
	// Ids sorted by their frequencies (lowest -> greatest)
	ids []int
}

func (d *Day01) Parse(input string) error {
	counts := make(map[int]int)
	for f := range strings.FieldsSeq(input) {
		id, err := strconv.Atoi(f)
		if err != nil {
			return err
		}
		counts[id]++
	}

	d.ids = slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})
	return nil
}

func (d *Day01) Part1() (int, error) {
	return d.product(d.ids[len(d.ids)-3:]), nil
}

func (d *Day01) Part2() (int, error) {
	return d.product(d.ids[:3]), nil
}

func (d *Day01) product(keys []int) int {
	res := 1
	for _, k := range keys {
		res *= k
	}
	return res
}
