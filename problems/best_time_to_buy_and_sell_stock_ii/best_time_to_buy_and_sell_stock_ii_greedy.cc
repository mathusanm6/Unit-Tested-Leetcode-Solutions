#include "best_time_to_buy_and_sell_stock_ii.h"

#include <algorithm>
#include <cstddef>
#include <vector>

int maxProfit(const std::vector<int>& prices) {
    if (prices.empty()) {
        return 0;
    }

    int totalSum = 0;
    for (size_t i = 0; i < prices.size() - 1; ++i) {
        totalSum += std::max(0, prices[i + 1] - prices[i]);
    }
    return totalSum;
}
