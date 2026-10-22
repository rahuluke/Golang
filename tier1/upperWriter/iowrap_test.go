// tier1/iowrap/iowrap_test.go
package iowrap

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestRot13Reader(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"lowercase", "hello", "uryyb"},
		{"uppercase", "HELLO", "URY YB"},
		{"mixed", "Hello World", "Uryyb Jbeyq"},
		{"numbers unchanged", "abc123", "nop123"},
		{"empty", "", ""},
		{"symbols", "a!b@c", "n!o@p"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRot13Reader(strings.NewReader(tt.input))
			got, _ := io.ReadAll(r)
			if string(got) != tt.want {
				t.Errorf("rot13(%q) = %q, want %q", tt.input, string(got), tt.want)
			}
		})
	}
}
func TestUpperWriter(t *testing.T) {
	var buf bytes.Buffer
	w := NewUpperWriter(&buf)
	_, err := w.Write([]byte("hello World 123"))
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != "HELLO WORLD 123" {
		t.Errorf("got %q, want %q", buf.String(), "HELLO WORLD 123")
	}
}

func TestChain(t *testing.T) {

	var buf bytes.Buffer
	n, err := Chain(strings.NewReader("hello world"), &buf)
	if err != nil {
		t.Fatal(err)
	}
	if n != 11 {
		t.Errorf("bytes copied = %d, want 11", n)
	}
	// wantt := "URY YB JBEYQ"
	if buf.String() != "URY YB JBEYQ" {
		t.Errorf("chain output = %q, want %q", buf.String(), "URY YB JBEYQ")
	}
}

func TestRot13IsInvolution(t *testing.T) {
	original := "The Quick Brown Fox"
	r1 := NewRot13Reader(strings.NewReader(original))
	once, _ := io.ReadAll(r1)
	r2 := NewRot13Reader(bytes.NewReader(once))
	twice, _ := io.ReadAll(r2)
	if string(twice) != original {
		t.Errorf("rot13(rot13(%q)) = %q, want %q", original, string(twice), original)
	}
}
