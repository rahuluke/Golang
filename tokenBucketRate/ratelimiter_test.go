package ratelimit

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNewValidation(t *testing.T) {
	tests := []struct {
		name  string
		rate  float64
		burst int
	}{
		{"zero rate", 0, 5},
		{"negative rate", -1, 5},
		{"zero burst", 10, 0},
		{"negative burst", 10, -3},
		{"above ticker ceiling", 2000, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, err := New(tt.rate, tt.burst)
			if err == nil {
				l.Close()
				t.Fatalf("New(%g, %d) = no error, want error", tt.rate, tt.burst)
			}
		})
	}
}

func TestBucketStartsFullAndDoesNotGoNegative(t *testing.T) {
	l, err := New(1, 5)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	for i := 0; i < 5; i++ {
		if !l.Allow() {
			t.Fatalf("Allow() #%d = false, bucket should start full", i+1)
		}
	}
	if l.Allow() {
		t.Error("6th Allow() = true, want false (bucket must not go negative)")
	}
}

func TestRefillReplenishesOverTime(t *testing.T) {
	l, err := New(200, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	if !l.Allow() {
		t.Fatal("first Allow() = false, want true")
	}
	if l.Allow() {
		t.Fatal("second immediate Allow() = true, want false")
	}
	time.Sleep(20 * time.Millisecond)
	if !l.Allow() {
		t.Error("Allow() after 20ms = false, want true (refill missing)")
	}
}

func TestWaitConsumesAToken(t *testing.T) {
	l, err := New(10, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	if err := l.Wait(context.Background()); err != nil {
		t.Fatalf("Wait() = %v, want nil", err)
	}
	if !l.Allow() {
		t.Error("Allow() after Wait = false, want true (2-token burst)")
	}
	if l.Allow() {
		t.Error("second Allow() = true, want false")
	}
}

func TestWaitRespectsContextDeadline(t *testing.T) {
	l, err := New(0.5, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	if !l.Allow() {
		t.Fatal("failed to drain the initial token")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := l.Wait(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Wait() = %v, want context.DeadlineExceeded", err)
	}
}
