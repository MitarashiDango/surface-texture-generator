package parallel

import (
	"runtime"
	"sync"
)

func Rows(count int, processRow func(row int)) {
	workers := min(runtime.GOMAXPROCS(0), count)
	var group sync.WaitGroup
	for worker := range workers {
		start, end := count*worker/workers, count*(worker+1)/workers
		group.Go(func() {
			for row := start; row < end; row++ {
				processRow(row)
			}
		})
	}
	group.Wait()
}
