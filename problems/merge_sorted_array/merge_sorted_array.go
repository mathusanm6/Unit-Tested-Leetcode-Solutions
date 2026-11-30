package merge_sorted_array

func merge(nums1 []int, m int, nums2 []int, n int) {
	var k = m + n - 1
	var i = m - 1
	var j = n - 1

	for j >= 0 {
		if i >= 0 && nums1[i] > nums2[j] {
			nums1[k] = nums1[i]
			i -= 1
		} else {
			nums1[k] = nums2[j]
			j -= 1
		}
		k -= 1
	}
}
