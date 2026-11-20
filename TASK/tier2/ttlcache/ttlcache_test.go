package ttlcache

import (
	"sync"
	"testing"
	"time"
)

func TestTTLCache_SetGet(t *testing.T) {
	c := NewTTLCache(1 * time.Second)
	c.Set("key", "value")

	got, ok := c.Get("key")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if got != "value" {
		t.Errorf("got %v, want %v", got, "value")
	}
}

func TestTTLCache_Expiry(t *testing.T) {
	c := NewTTLCache(50 * time.Millisecond)
	c.Set("key", "value")

	if _, ok := c.Get("key"); !ok {
		t.Fatal("key should exist before TTL")
	}

	time.Sleep(100 * time.Millisecond)

	if _, ok := c.Get("key"); ok {
		t.Error("key should be expired")
	}
}

func TestTTLCache_Delete(t *testing.T) {
	c := NewTTLCache(1 * time.Second)
	c.Set("key", "value")
	c.Delete("key")

	if _, ok := c.Get("key"); ok {
		t.Error("key should be deleted")
	}
}

func TestTTLCache_Concurrent(t *testing.T) {
	c := NewTTLCache(1 * time.Second)
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Set("key", j)
			}
		}(i)
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Get("key")
			}
		}()
	}

	wg.Wait()
}

// --- Benchmarks ---

func BenchmarkTTLCache_Get(b *testing.B) {
	c := NewTTLCache(1 * time.Second)
	c.Set("key", "value")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get("key")
	}
}

func BenchmarkSyncMapTTLCache_Get(b *testing.B) {
	c := NewSyncMapTTLCache(1 * time.Second)
	c.Set("key", "value")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get("key")
	}
}

func BenchmarkTTLCache_Set(b *testing.B) {
	c := NewTTLCache(1 * time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Set("key", "value")
	}
}

func BenchmarkSyncMapTTLCache_Set(b *testing.B) {
	c := NewSyncMapTTLCache(1 * time.Second)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Set("key", "value")
	}
}
