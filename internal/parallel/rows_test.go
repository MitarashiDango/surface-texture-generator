package parallel_test

import (
	"runtime"
	"slices"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/parallel"
)

func TestRowsProcessesEveryRowOnce(t *testing.T) {
	const workers = 3
	previous := runtime.GOMAXPROCS(workers)
	defer runtime.GOMAXPROCS(previous)

	for _, count := range []int{0, 1, workers - 1, workers, 1000} {
		calls := make([]int, count)

		parallel.Rows(count, func(row int) {
			calls[row]++
		})

		if slices.ContainsFunc(calls, func(n int) bool { return n != 1 }) {
			t.Errorf("%d rows: calls per row = %v; want 1 for every row", count, calls)
		}
	}
}
