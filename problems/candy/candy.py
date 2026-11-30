def candy(ratings: list[int]) -> int:
    n = len(ratings)
    candies = [1] * n

    # Left to Right Pass
    for i in range(1, n):
        if ratings[i - 1] < ratings[i]:
            candies[i] = candies[i - 1] + 1

    # Right to Left Pass + Running Sum
    total_candies = candies[n - 1]
    for i in range(n - 2, -1, -1):
        if ratings[i] > ratings[i + 1]:
            candies[i] = max(candies[i], candies[i + 1] + 1)
        total_candies += candies[i]

    return total_candies
