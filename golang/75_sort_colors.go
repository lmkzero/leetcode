package golang

/*
 * @lc app=leetcode.cn id=75 lang=golang
 *
 * [75] Sort Colors
 *
 * https://leetcode.cn/problems/sort-colors/description/
 *
 * algorithms
 * Medium (63.92%)
 * Likes:    2138
 * Dislikes: 0
 * Total Accepted:    1.1M
 * Total Submissions: 1.6M
 * Testcase Example:  '[2,0,2,1,1,0]'
 *
 * You are given an array nums with n objects colored red, white, or blue, sort
 * them in-place so that objects of the same color are adjacent, with the
 * colors in the order red, white, and blue.
 *
 * We will use the integers 0, 1, and 2 to represent the color red, white, and
 * blue, respectively.
 *
 * You must solve this problem without using the library's sort function.
 *
 *
 * Example 1:
 *
 *
 * Input: nums = [2,0,2,1,1,0]
 *
 * Output: [0,0,1,1,2,2]
 *
 * Explanation:
 *
 * The array has two 0s, two 1s, and two 2s. Sorting them in-place places all
 * 0s first, then all 1s, then all 2s.
 *
 *
 * Example 2:
 *
 *
 * Input: nums = [2,0,1]
 *
 * Output: [0,1,2]
 *
 * Explanation:
 *
 * The array has one each of 0, 1, and 2, arranged in-place in the order 0, 1,
 * 2.
 *
 *
 *
 * Constraints:
 *
 *
 * n == nums.length
 * 1 <= n <= 300
 * nums[i] is either 0, 1, or 2.
 *
 *
 *
 * Follow up: Could you come up with a one-pass algorithm using only constant
 * extra space?
 *
 */

// @lc code=start
func sortColors(nums []int) {
	i, j, k := 0, 0, len(nums)-1
	for j <= k {
		switch nums[j] {
		case 0:
			nums[i], nums[j] = nums[j], nums[i]
			i++
			j++
		case 1:
			j++
		default:
			nums[j], nums[k] = nums[k], nums[j]
			k--
		}
	}
}

// @lc code=end
