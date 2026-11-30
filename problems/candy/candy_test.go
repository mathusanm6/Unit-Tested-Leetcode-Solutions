package candy

import "testing"

func TestCandy(t *testing.T) {
	tests := []struct {
		name     string
		ratings  []int
		expected int
	}{
		{
			name:     "basic_example_1",
			ratings:  []int{1, 0, 2},
			expected: 5,
		},
		{
			name:     "basic_example_2",
			ratings:  []int{1, 2, 2},
			expected: 4,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := candy(tc.ratings); got != tc.expected {
				t.Errorf("got %d, want %d", got, tc.expected)
			}
		})
	}
}
