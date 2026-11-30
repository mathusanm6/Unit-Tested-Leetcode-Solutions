package best_time_to_buy_and_sell_stock_ii

import "testing"

func TestMaxProfit(t *testing.T) {
	tests := []struct {
		name     string
		prices   []int
		expected int
	}{
		{
			name:     "basic_example_1",
			prices:   []int{7, 1, 5, 3, 6, 4},
			expected: 7,
		},
		{
			name:     "basic_example_2",
			prices:   []int{1, 2, 3, 4, 5},
			expected: 4,
		},
		{
			name:     "basic_example_3",
			prices:   []int{7, 6, 4, 3, 1},
			expected: 0,
		},
		{
			name:     "single_element",
			prices:   []int{5},
			expected: 0,
		},
		{
			name:     "two_elements_profit",
			prices:   []int{1, 5},
			expected: 4,
		},
		{
			name:     "two_elements_no_profit",
			prices:   []int{5, 1},
			expected: 0,
		},
		{
			name:     "all_same_prices",
			prices:   []int{3, 3, 3, 3},
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := maxProfit(tc.prices); got != tc.expected {
				t.Errorf("got %d, want %d", got, tc.expected)
			}
		})
	}
}
