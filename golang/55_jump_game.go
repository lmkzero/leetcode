package golang

func canJump(nums []int) bool {
	rightMost := 0
	for i, n := range nums {
		if rightMost < i {
			return false
		}
		rightMost = max(rightMost, i+n)
	}
	return true
}
