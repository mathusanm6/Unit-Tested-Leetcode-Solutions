package candy

func candy(ratings []int) int {
	var n int = len(ratings)

	var candies []int = make([]int, n)
	for i := range n {
		candies[i] = 1
	}

	// Left to Right Pass
	for i := 1; i < n; i++ {
		if ratings[i] > ratings[i-1] {
			candies[i] = candies[i-1] + 1
		}
	}

	// Right to Left Pass + Running Sum
	var total_candies int = candies[n-1]
	for i := n - 2; i >= 0; i-- {
		if ratings[i] > ratings[i+1] {
			candies[i] = max(candies[i], candies[i+1]+1)
		}
		total_candies += candies[i]
	}

	return total_candies
}
