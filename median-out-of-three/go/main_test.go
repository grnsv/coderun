package main

import (
	"strings"
	"testing"
)

func Test_getMid(t *testing.T) {
	tests := []struct {
		in  string
		out string
	}{
		{
			in:  "1 2 3",
			out: "2",
		},
		{
			in:  "1000 -1000 0",
			out: "0",
		},
		{
			in:  "3 1 3",
			out: "3",
		},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			w := &strings.Builder{}
			getMid(strings.NewReader(tt.in), w)
			if got := w.String(); got != tt.out {
				t.Errorf("getMid() = %v, want %v", got, tt.out)
			}
		})
	}
}

func Benchmark_getMid(b *testing.B) {
	w := &strings.Builder{}
	for b.Loop() {
		getMid(strings.NewReader("1000 -1000 0"), w)
		w.Reset()
	}
}
