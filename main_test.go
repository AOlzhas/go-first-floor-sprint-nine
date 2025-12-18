package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("size=0", func(t *testing.T) {
		got := generateRandomElements(0)
		if len(got) != 0 {
			t.Fatalf("expected empty slice, got len=%d", len(got))
		}
	})

	t.Run("size<0", func(t *testing.T) {
		got := generateRandomElements(-5)
		if len(got) != 0 {
			t.Fatalf("expected empty slice, got len=%d", len(got))
		}
	})

	t.Run("size=10, all positive", func(t *testing.T) {
		got := generateRandomElements(10)
		if len(got) != 10 {
			t.Fatalf("expected len=10, got len=%d", len(got))
		}
		for i, v := range got {
			if v <= 0 {
				t.Fatalf("expected positive numbers, got[%d]=%d", i, v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if got := maximum([]int{}); got != 0 {
			t.Fatalf("expected 0 for empty slice, got %d", got)
		}
	})

	t.Run("single", func(t *testing.T) {
		if got := maximum([]int{7}); got != 7 {
			t.Fatalf("expected 7, got %d", got)
		}
	})

	t.Run("many", func(t *testing.T) {
		in := []int{3, 1, 10, 2, 9}
		if got := maximum(in); got != 10 {
			t.Fatalf("expected 10, got %d", got)
		}
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if got := maxChunks([]int{}); got != 0 {
			t.Fatalf("expected 0 for empty slice, got %d", got)
		}
	})

	t.Run("less than chunks", func(t *testing.T) {
		in := []int{5, 2, 9}
		want := maximum(in)
		got := maxChunks(in)
		if got != want {
			t.Fatalf("expected %d, got %d", want, got)
		}
	})

	t.Run("compare with maximum", func(t *testing.T) {
		in := []int{1, 7, 3, 9, 2, 8, 4, 6, 5, 10, 11}
		want := maximum(in)
		got := maxChunks(in)
		if got != want {
			t.Fatalf("expected %d, got %d", want, got)
		}
	})
}
