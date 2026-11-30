#include <vector>
#include "jump_game.h"

bool canJump(std::vector<int> &nums) {
    const int n = static_cast<int>(nums.size());
    int goalPost = n - 1;
    for (int i = n - 2; i >= 0; i--) {
        if (i + nums[i] >= goalPost) {
            goalPost = i;
        }
    }

    return goalPost == 0;
}
