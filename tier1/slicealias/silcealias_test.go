package slicealias

import (
	"testing"
)

func TestAppendWithCapGreater(t *testing.T) {

	// original := []int{1, 2}
	_ = make([]int, 0, 0)

	s := make([]int, 2, 5)
	s[0] = 1
	s[1] = 2

	result := AppendWithCapGreater(s, 3)

	if len(result) != 3 {
		t.Fatalf("result len = %d, want 3", len(result))
	}
	if result[2] != 3 {
		t.Errorf("result[2] = %d, want 3", result[2])
	}

	if len(s) != 2 {
		t.Errorf("caller slice len = %d, want 2 (unchanged)", len(s))
	}
}

func TestAppendWithCapEqual(t *testing.T) {
	s := make([]int, 3, 3)
	s[0] = 1
	s[1] = 2
	s[2] = 3

	result := AppendWithCapEqual(s, 4)

	if len(result) != 4 {
		t.Fatalf("result len = %d, want 4", len(result))
	}
	if result[3] != 4 {
		t.Errorf("result[3] = %d, want 4", result[3])
	}

	if len(s) != 3 {
		t.Errorf("caller slice len = %d, want 3 (unchanged)", len(s))
	}
}

func TestAppendInPlaceDoesNotChangeCallerLen(t *testing.T) {
	s := make([]int, 2, 5)
	s[0] = 10
	s[1] = 20

	AppendInPlace(s, 30)

	if len(s) != 2 {
		t.Errorf("caller len after AppendInPlace = %d, want 2", len(s))
	}
}

func TestAppendAndReturn(t *testing.T) {
	s := []int{1, 2}
	s = AppendAndReturn(s, 3)

	if len(s) != 3 {
		t.Fatalf("len = %d, want 3", len(s))
	}
	if s[2] != 3 {
		t.Errorf("s[2] = %d, want 3", s[2])
	}
}

func TestDemonstrateCallerView(t *testing.T) {
	capGreaterLen, capEqualLen := DemonstrateCallerView()

	if capGreaterLen != 2 {
		t.Errorf("cap>len caller len = %d, want 2", capGreaterLen)
	}
	if capEqualLen != 3 {
		t.Errorf("cap==len caller len = %d, want 3", capEqualLen)
	}
}
