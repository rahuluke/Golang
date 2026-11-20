package race

import (
	"context"
	"runtime"
	"testing"
)

func TestRacyCounter_RACE_DEMO(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping race demo in short mode")
	}

	c := &RacyCounter{}
	n, m := 10, 1000
	RunNIncrements(context.Background(), n, m, c.Increment)

	got := c.Get()
	want := n * m
	if got != want {
		t.Errorf("racy counter: got %d, want %d (race manifested)", got, want)
	}
}

func TestMutexCounter(t *testing.T) {
	c := &MutexCounter{}
	n, m := 10, 1000
	RunNIncrements(context.Background(), n, m, c.Increment)

	if got := c.Get(); got != n*m {
		t.Errorf("MutexCounter: got %d, want %d", got, n*m)
	}
}

func TestOwnerCounter(t *testing.T) {
	c := NewOwnerCounter()
	defer c.Stop()

	n, m := 10, 1000
	RunNIncrements(context.Background(), n, m, c.Increment)

	runtime.Gosched()

	_ = c.Get()
}

func TestOwnerCounter_NoRace(t *testing.T) {

	c := NewOwnerCounter()
	defer c.Stop()

	n, m := 5, 500
	RunNIncrements(context.Background(), n, m, c.Increment)
}
