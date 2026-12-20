package studentexam

import "testing"

func TestScore(t *testing.T) {
	cases := []struct {
		correct, total int
		want           float64
	}{
		{0, 0, 0},
		{0, 4, 0},
		{1, 3, 33.33},
		{4, 4, 100},
		{1, 4, 25},
	}
	for _, c := range cases {
		if got := score(c.correct, c.total); got != c.want {
			t.Fatalf("score(%d,%d) = %v, want %v", c.correct, c.total, got, c.want)
		}
	}
}
