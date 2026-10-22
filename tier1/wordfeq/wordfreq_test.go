package wordfreq

import (
	"strings"
	"testing"
)

func TestCountWords(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    map[string]int
		wantErr bool
	}{
		{
			name:  "simple words",
			input: "hello world hello",
			want:  map[string]int{"hello": 2, "world": 1},
		},
		{
			name:  "multiple spaces and tabs",
			input: "go\tgo   go",
			want:  map[string]int{"go": 3},
		},
		{
			name:  "empty input",
			input: "",
			want:  map[string]int{},
		},
		{
			name:  "mixed case preserved",
			input: "Hello hello HELLO",
			want:  map[string]int{"Hello": 1, "hello": 1, "HELLO": 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CountWords(strings.NewReader(tt.input))
			if (err != nil) != tt.wantErr {
				t.Fatalf("CountWords() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("CountWords() = %v (len %d), want %v (len %d)", got, len(got), tt.want, len(tt.want))
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Errorf("CountWords()[%q] = %d, want %d", k, got[k], v)
				}
			}
		})
	}
}

func TestTopN(t *testing.T) {
	tests := []struct {
		name string
		freq map[string]int
		n    int
		want [][2]string
	}{
		{
			name: "top 2 of 3 words",
			freq: map[string]int{"a": 5, "b": 3, "c": 1},
			n:    2,
			want: [][2]string{{"a", "5"}, {"b", "3"}},
		},
		{
			name: "n larger than map size",
			freq: map[string]int{"x": 1},
			n:    10,
			want: [][2]string{{"x", "1"}},
		},
		{
			name: "empty map",
			freq: map[string]int{},
			n:    5,
			want: [][2]string{},
		},
		{
			name: "tie broken alphabetically",
			freq: map[string]int{"b": 2, "a": 2, "c": 1},
			n:    3,
			want: [][2]string{{"a", "2"}, {"b", "2"}, {"c", "1"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopN(tt.freq, tt.n)
			if len(got) != len(tt.want) {
				t.Fatalf("TopN() len = %d, want %d", len(got), len(tt.want))
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("TopN()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}
