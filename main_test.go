package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(10)
	if len(data) != 10 {
		t.Fatalf("expected slice length 10, got %d", len(data))
	}

	data = generateRandomElements(0)
	if len(data) != 0 {
		t.Fatalf("expected empty slice, got %d", len(data))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{5}, 5},
		{"multiple elements", []int{1, 3, 2, 10, 7}, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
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
		{"empty slice", []int{}, 0},
		{"single element", []int{7}, 7},
		{"small slice", []int{1, 5, 3, 9, 2}, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}
