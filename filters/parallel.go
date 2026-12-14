package filters

import (
	"runtime"
	"sync"
	"sync/atomic"
)

const rowChunk = 16

func parallelRows(rows int, fn func(y0, y1 int)) {
	workers := runtime.GOMAXPROCS(0)
	if max := (rows + rowChunk - 1) / rowChunk; workers > max {
		workers = max
	}
	if workers <= 1 {
		fn(0, rows)
		return
	}

	var next int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for {
				y0 := int(atomic.AddInt64(&next, rowChunk)) - rowChunk
				if y0 >= rows {
					return
				}
				y1 := y0 + rowChunk
				if y1 > rows {
					y1 = rows
				}
				fn(y0, y1)
			}
		}()
	}
	wg.Wait()
}
