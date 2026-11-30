def maxProfit(prices: list[int]) -> int:
    total_sum = 0
    for i in range(len(prices) - 1):
        total_sum += max(0, prices[i + 1] - prices[i])
    return total_sum
