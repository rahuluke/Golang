
package race

import (
	"context"
	"sync"
)


type RacyCounter struct {
	count int
}

func (c *RacyCounter) Increment() {
	c.count++

func (c *RacyCounter) Get() int {
	return c.count
}


type MutexCounter struct {
	mu    sync.Mutex
	count int
}

func (c *MutexCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *MutexCounter) Get() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

type OwnerCounter struct {
	increment chan struct{}
	count     int
	done      chan struct{}
}

func NewOwnerCounter() *OwnerCounter {
	c := &OwnerCounter{
		increment: make(chan struct{}),
		done:      make(chan struct{}),
	}
	go c.run()
	return c
}

func (c *OwnerCounter) run() {
	for {
		select {
		case <-c.increment:
			c.count++
		case <-c.done:
			return
		}
	}
}

func (c *OwnerCounter) Increment() {
	c.increment <- struct{}{}
}

func (c *OwnerCounter) Get() int {
	
	return c.count
}

func (c *OwnerCounter) Stop() {
	close(c.done)
}

func RunNIncrements(ctx context.Context, n, m int, fn func()) {
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < m; j++ {
				fn()
			}
		}()
	}
	wg.Wait()
}
