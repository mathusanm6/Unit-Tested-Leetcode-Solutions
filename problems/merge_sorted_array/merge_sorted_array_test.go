package merge_sorted_array

import (
	"slices"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name     string
		nums1    []int
		m        int
		nums2    []int
		n        int
		expected []int
	}{
		{
			name:     "basic_case",
			nums1:    []int{1, 2, 3, 0, 0, 0},
			m:        3,
			nums2:    []int{2, 5, 6},
			n:        3,
			expected: []int{1, 2, 2, 3, 5, 6},
		},
		{
			name:     "both_empty",
			nums1:    []int{},
			m:        0,
			nums2:    []int{},
			n:        0,
			expected: []int{},
		},
		{
			name:     "num1_empty",
			nums1:    []int{0},
			m:        0,
			nums2:    []int{1},
			n:        1,
			expected: []int{1},
		},
		{
			name:     "num2_empty",
			nums1:    []int{1},
			m:        1,
			nums2:    []int{},
			n:        0,
			expected: []int{1},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nums1 := append([]int(nil), tc.nums1...)
			merge(nums1, tc.m, tc.nums2, tc.n)
			if !slices.Equal(nums1, tc.expected) {
				t.Errorf("got %v, want %v", nums1, tc.expected)
			}
		})
	}
}
