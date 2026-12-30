package golang

func jump(nums []int) int {
	length := len(nums)
	lastPosition, maxPosition := 0, 0
	steps := 0
	for i := 0; i < length-1; i++ {
		maxPosition = max(maxPosition, nums[i]+i)
		if i == lastPosition {
			lastPosition = maxPosition
			steps++
		}
	}
	return steps
}
