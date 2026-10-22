package urlchecker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckURLs_AllReachable(t *testing.T) {
	servers := make([]*httptest.Server, 3)
	for i := range servers {
		servers[i] = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer servers[i].Close()
	}

	urls := make([]string, 3)
	for i, s := range servers {
		urls[i] = s.URL
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	results := CheckURLs(ctx, urls, 2)

	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	for _, r := range results {
		if r.Status != http.StatusOK {
			t.Errorf("URL %s: status = %d, want 200", r.URL, r.Status)
		}
		if r.Err != nil {
			t.Errorf("URL %s: unexpected error: %v", r.URL, r.Err)
		}
	}
}

func TestCheckURLs_ContextCancelled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Second)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	results := CheckURLs(ctx, []string{server.URL}, 1)
	elapsed := time.Since(start)

	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if elapsed > 2*time.Second {
		t.Errorf("took %v, expected quick cancellation", elapsed)
	}
}

func TestCheckURLs_Unreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	results := CheckURLs(ctx, []string{"http://127.0.0.1:1"}, 1)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].Err == nil {
		t.Error("expected error for unreachable URL")
	}
}
