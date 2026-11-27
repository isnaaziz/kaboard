package kafka

import (
	"slices"
	"testing"
	"time"
)

func TestRing(t *testing.T) {
	cases := []struct {
		name   string
		limit  int
		pushes int
		want   []int
	}{
		{"empty", 3, 0, []int{}},
		{"partial", 3, 2, []int{1, 2}},
		{"exact", 3, 3, []int{1, 2, 3}},
		{"wrapped", 3, 7, []int{5, 6, 7}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRing[int](c.limit)
			for i := 1; i <= c.pushes; i++ {
				r.push(i)
			}
			if got := r.all(); !slices.Equal(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestNextInterval(t *testing.T) {
	cases := []struct {
		took time.Duration
		want time.Duration
	}{
		{100 * time.Millisecond, sampleEvery},
		{2 * time.Second, 8 * time.Second},
		{10 * time.Second, 40 * time.Second},
		{20 * time.Second, maxSampleEvery},
	}
	for _, c := range cases {
		if got := nextInterval(c.took); got != c.want {
			t.Errorf("nextInterval(%s) = %s, want %s", c.took, got, c.want)
		}
	}
}
