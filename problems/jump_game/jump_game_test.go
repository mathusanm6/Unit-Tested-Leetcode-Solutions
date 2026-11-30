package jump_game

import "testing"

func TestCanJump(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected bool
	}{
		{
			name:     "reachable_end",
			nums:     []int{2, 3, 1, 1, 4},
			expected: true,
		},
		{
			name:     "blocked_at_zero",
			nums:     []int{3, 2, 1, 0, 4},
			expected: false,
		},
		{
			name:     "single_element",
			nums:     []int{0},
			expected: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := canJump(tc.nums); got != tc.expected {
				t.Errorf("got %v, want %v", got, tc.expected)
			}
		})
	}
}
