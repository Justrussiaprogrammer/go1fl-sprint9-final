package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		wantSize int
	}{
		{name: "zero size", size: 0, wantSize: 0},
		{name: "negative size", size: -5, wantSize: 0},
		{name: "single element", size: 1, wantSize: 1},
		{name: "small size", size: 10, wantSize: 10},
		{name: "large size", size: 100_000, wantSize: 100_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if got == nil {
				t.Fatal("generateRandomElements() returned nil, want non-nil slice")
			}
			if len(got) != tt.wantSize {
				t.Fatalf("generateRandomElements(%d) returned %d elements, want %d",
					tt.size, len(got), tt.wantSize)
			}
			for i, value := range got {
				if value <= 0 {
					t.Fatalf("element %d = %d, want positive number", i, value)
				}
			}
		})
	}
}

func TestGenerateRandomElementsIsRandom(t *testing.T) {
	got := generateRandomElements(1000)

	for _, value := range got[1:] {
		if value != got[0] {
			return
		}
	}
	t.Fatal("all generated elements are equal, want random values")
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "two elements", data: []int{3, 7}, want: 7},
		{name: "max at start", data: []int{9, 1, 2, 3}, want: 9},
		{name: "max in middle", data: []int{1, 2, 9, 3}, want: 9},
		{name: "max at end", data: []int{1, 2, 3, 9}, want: 9},
		{name: "all equal", data: []int{5, 5, 5, 5}, want: 5},
		{name: "ascending", data: []int{1, 2, 3, 4, 5}, want: 5},
		{name: "descending", data: []int{5, 4, 3, 2, 1}, want: 5},
		{name: "large values", data: []int{1, 2_147_483_647, 100}, want: 2_147_483_647},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "single element", data: []int{42}, want: 42},
		{name: "fewer elements than chunks", data: []int{1, 5, 3}, want: 5},
		{name: "exactly one element per chunk", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{
			name: "max in first chunk",
			data: []int{100, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
			want: 100,
		},
		{
			name: "max in last chunk",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 100},
			want: 100,
		},
		{
			name: "size not divisible by chunks, max in tail",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 100},
			want: 100,
		},
		{
			name: "size not divisible by chunks, max at the very end",
			data: []int{
				1, 1, 1, 1, 1, 1, 1, 1,
				1, 1, 1, 1, 1, 1, 1, 1,
				1, 1, 1, 1, 1, 1, 1, 100,
			},
			want: 100,
		},
		{name: "all equal", data: []int{7, 7, 7, 7, 7, 7, 7, 7, 7}, want: 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

// TestMaxChunksMatchesMaximum checks that both approaches agree on random data
// of many different sizes, including sizes around multiples of CHUNKS.
func TestMaxChunksMatchesMaximum(t *testing.T) {
	for size := 0; size <= 100; size++ {
		data := generateRandomElements(size)

		if got, want := maxChunks(data), maximum(data); got != want {
			t.Fatalf("size %d: maxChunks() = %d, maximum() = %d", size, got, want)
		}
	}

	data := generateRandomElements(1_000_003)
	if got, want := maxChunks(data), maximum(data); got != want {
		t.Fatalf("large slice: maxChunks() = %d, maximum() = %d", got, want)
	}
}
