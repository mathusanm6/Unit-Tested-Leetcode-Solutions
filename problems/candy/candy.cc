#include "candy.h"

#include <algorithm>
#include <vector>

int candy(std::vector<int>& ratings) {
    const int n = static_cast<int>(ratings.size());
    std::vector<int> candies(n, 1);

    // Left to Right Pass
    for (int i = 1; i < n; i++) {
        if (ratings[i] > ratings[i - 1]) {
            candies[i] = candies[i - 1] + 1;
        }
    }

    // Right to Left Pass + Running Sum
    int totalCandies = candies[n - 1];
    for (int i = n - 2; i >= 0; i--) {
        if (ratings[i] > ratings[i + 1]) {
            candies[i] = std::max(candies[i], candies[i + 1] + 1);
        }
        totalCandies += candies[i];
    }

    return totalCandies;
}
