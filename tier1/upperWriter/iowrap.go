package iowrap

import (
	"io"
)

type rot13Reader struct {
	r io.Reader
}

func (r *rot13Reader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	for i := 0; i < n; i++ {
		p[i] = rot13Byte(p[i])
	}
	return n, err
}

func rot13Byte(b byte) byte {
	switch {
	case b >= 'a' && b <= 'z':
		return 'a' + (b-'a'+13)%26
	case b >= 'A' && b <= 'Z':
		return 'A' + (b-'A'+13)%26
	default:
		return b
	}
}

type upperWriter struct {
	w io.Writer
}

func (w *upperWriter) Write(p []byte) (int, error) {
	for i := range p {
		if p[i] >= 'a' && p[i] <= 'z' {
			p[i] = p[i] - 'a' + 'A'
		}
	}
	return w.w.Write(p)
}

func NewRot13Reader(r io.Reader) io.Reader {
	return &rot13Reader{r: r}
}

func NewUpperWriter(w io.Writer) io.Writer {
	return &upperWriter{w: w}
}

func Chain(r io.Reader, w io.Writer) (int64, error) {
	rot13 := NewRot13Reader(r)
	upper := NewUpperWriter(w)
	return io.Copy(upper, rot13)
}
