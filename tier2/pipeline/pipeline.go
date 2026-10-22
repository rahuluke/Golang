package pipeline

import (
	"context"
	"runtime"
	"sync"
)

func Pipeline(ctx context.Context, input []int, transformers int) (merged []int, goroutinesBefore, goroutinesAfter int) {
	goroutinesBefore = runtime.NumGoroutine()

	generated := make(chan int, len(input))
	go func() {
		defer close(generated)
		for _, v := range input {
			select {
			case generated <- v:
			case <-ctx.Done():
				return
			}
		}
	}()

	transformChans := make([]chan int, transformers)
	var wg sync.WaitGroup

	for i := range transformChans {
		transformChans[i] = make(chan int, len(input))
		wg.Add(1)
		go func(id int, out chan int) {
			defer wg.Done()
			defer close(out)
			for v := range generated {
				select {
				case out <- transform(v, id):
				case <-ctx.Done():
					return
				}
			}
		}(i, transformChans[i])
	}

	mergedCh := make(chan int, len(input)*transformers)
	go func() {
		var mergeWG sync.WaitGroup
		for _, ch := range transformChans {
			mergeWG.Add(1)
			go func(c chan int) {
				defer mergeWG.Done()
				for v := range c {
					mergedCh <- v
				}
			}(ch)
		}
		mergeWG.Wait()
		close(mergedCh)
	}()

	merged = make([]int, 0, len(input)*transformers)
	for v := range mergedCh {
		merged = append(merged, v)
	}

	wg.Wait()
	goroutinesAfter = runtime.NumGoroutine()
	return merged, goroutinesBefore, goroutinesAfter
}

func transform(v, id int) int {
	return v * (id + 1)
}
