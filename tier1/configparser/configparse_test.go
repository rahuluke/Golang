package configparser

import (
	"errors"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    map[string]string
		wantErr bool
		errLine int
	}{
		{
			name:  "simple key-value",
			input: "host=localhost\nport=8080",
			want:  map[string]string{"host": "localhost", "port": "8080"},
		},
		{
			name:  "comments and empty lines",
			input: "# This is a comment\n\nkey1=val1\n  # indented comment\nkey2=val2",
			want:  map[string]string{"key1": "val1", "key2": "val2"},
		},
		{
			name:  "duplicate key last wins",
			input: "a=1\na=2",
			want:  map[string]string{"a": "2"},
		},
		{
			name:    "missing equals",
			input:   "justakey",
			wantErr: true,
			errLine: 1,
		},
		{
			name:    "empty key",
			input:   "=value",
			wantErr: true,
			errLine: 1,
		},
		{
			name:    "invalid char in key",
			input:   "bad-key=val",
			wantErr: true,
			errLine: 1,
		},
		{
			name:    "error on line 3",
			input:   "a=1\nb=2\nbroken",
			wantErr: true,
			errLine: 3,
		},
		{
			name:  "value can contain equals",
			input: "url=http://x.com?a=b",
			want:  map[string]string{"url": "http://x.com?a=b"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Parse(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				var pe *ParseError
				if !errors.As(err, &pe) {
					t.Fatalf("expected *ParseError, got %T: %v", err, err)
				}
				if pe.Line != tt.errLine {
					t.Errorf("ParseError.Line = %d, want %d", pe.Line, tt.errLine)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(cfg.Values) != len(tt.want) {
				t.Fatalf("got %d keys, want %d", len(cfg.Values), len(tt.want))
			}
			for k, v := range tt.want {
				if cfg.Values[k] != v {
					t.Errorf("Values[%q] = %q, want %q", k, cfg.Values[k], v)
				}
			}
		})
	}
}

func TestParseStrict_ErrorsIs(t *testing.T) {

	_, err := ParseStrict("bad-key=val")
	if err == nil {
		t.Fatal("expected error")
	}

	if !errors.Is(err, ErrInvalidKey) {
		t.Errorf("errors.Is(err, ErrInvalidKey) = false, want true; err = %v", err)
	}

	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Error("errors.As should extract *ParseError")
	} else {
		if pe.Line != 1 {
			t.Errorf("line = %d, want 1", pe.Line)
		}
	}
}

func TestParseStrict_ValidInput(t *testing.T) {
	cfg, err := ParseStrict("good_key=value")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Values["good_key"] != "value" {
		t.Errorf("got %q, want %q", cfg.Values["good_key"], "value")
	}
}
