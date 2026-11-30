package jump_game

func canJump(nums []int) bool {
	var n int = len(nums)
	var goal_post int = n - 1
	for i := n - 2; i >= 0; i-- {
		if i+nums[i] >= goal_post {
			goal_post = i
		}
	}

	return goal_post == 0
}
