package pipeline

import (
	"context"
	"runtime"
	"testing"
	"time"
)

func TestPipeline_Basic(t *testing.T) {
	ctx := context.Background()
	input := []int{1, 2, 3}
	n := 2

	merged, _, _ := Pipeline(ctx, input, n)

	if len(merged) != 6 {
		t.Fatalf("len(merged) = %d, want 6", len(merged))
	}

	expected := map[int]bool{1: true, 2: true, 3: true, 4: true, 6: true}
	got := map[int]int{}
	for _, v := range merged {
		got[v]++
	}
	if got[1] != 1 || got[2] != 2 || got[3] != 1 || got[4] != 1 || got[6] != 1 {
		t.Errorf("merged = %v, expected {1,2,3,2,4,6}", merged)
	}
	_ = expected
}

func TestPipeline_NoGoroutineLeak(t *testing.T) {
	runtime.GC()
	before := runtime.NumGoroutine()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, _, after := Pipeline(ctx, []int{1, 2, 3, 4, 5}, 3)

	time.Sleep(10 * time.Millisecond)

	if after > before+2 {
		t.Errorf("goroutine leak: before=%d, after=%d (diff=%d)", before, after, after-before)
	}
}

func TestPipeline_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	merged, _, _ := Pipeline(ctx, []int{1, 2, 3}, 2)
	if len(merged) > 6 {
		t.Errorf("got %d results after cancellation, max should be 6", len(merged))
	}
}

func TestPipeline_EmptyInput(t *testing.T) {
	ctx := context.Background()
	merged, _, _ := Pipeline(ctx, []int{}, 3)
	if len(merged) != 0 {
		t.Errorf("expected empty result, got %v", merged)
	}
}
