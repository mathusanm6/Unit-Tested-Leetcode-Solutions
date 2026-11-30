def canJump(nums: list[int]) -> bool:
    n = len(nums)
    goal_post = n - 1
    for i in range(n - 2, -1, -1):
        if i + nums[i] >= goal_post:
            goal_post = i

    return goal_post == 0
