package best_time_to_buy_and_sell_stock_ii

func maxProfit(prices []int) int {
	total_sum := 0
	for i := range len(prices) - 1 {
		total_sum += max(0, prices[i+1]-prices[i])
	}
	return total_sum
}
