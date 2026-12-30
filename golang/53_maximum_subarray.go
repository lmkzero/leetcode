package golang

func maxSubArray(nums []int) int {
	ans, pre := nums[0], nums[0]
	for _, num := range nums[1:] {
		pre = max(pre+num, num)
		ans = max(ans, pre)
	}
	return ans
}
