package golang

import "math/rand"

/*
 * @lc app=leetcode.cn id=912 lang=golang
 *
 * [912] Sort an Array
 *
 * https://leetcode.cn/problems/sort-an-array/description/
 *
 * algorithms
 * Medium (47.68%)
 * Likes:    1258
 * Dislikes: 0
 * Total Accepted:    934.5K
 * Total Submissions: 2M
 * Testcase Example:  '[5,2,3,1]'
 *
 * Given an array of integers nums, sort the array in ascending order and
 * return it.
 *
 * You must solve the problem without using any built-in functions in
 * O(nlog(n)) time complexity and with the smallest space complexity
 * possible.
 *
 *
 * Example 1:
 *
 *
 * Input: nums = [5,2,3,1]
 * Output: [1,2,3,5]
 * Explanation: After sorting the array, the positions of some numbers are not
 * changed (for example, 2 and 3), while the positions of other numbers are
 * changed (for example, 1 and 5).
 *
 *
 * Example 2:
 *
 *
 * Input: nums = [5,1,1,2,0,0]
 * Output: [0,0,1,1,2,5]
 * Explanation: Note that the values of nums are not necessarily unique.
 *
 *
 *
 * Constraints:
 *
 *
 * 1 <= nums.length <= 5 * 10^4
 * -5 * 10^4 <= nums[i] <= 5 * 10^4
 *
 *
 */

// @lc code=start
func sortArray(nums []int) []int {
	var sortFunc func(nums []int, left, right int)
	sortFunc = func(nums []int, left, right int) {
		// 使用迭代 + 递归混合的方式：大区间走循环，小区间走递归
		for left < right {
			// 三路划分，返回等于基准的区间 [lt, gt]
			lt, gt := sortPartition(nums, left, right)
			// 划分结果：[left, lt-1] < 基准，[lt, gt] == 基准，[gt+1, right] > 基准
			// 等于基准的这一段已经就位，不再参与后续排序
			if lt-left < right-gt {
				// 左侧较短：递归处理左区间 [left, lt-1]
				sortFunc(nums, left, lt-1)
				// 循环继续处理右区间 [gt+1, right]
				left = gt + 1
			} else {
				// 右侧较短（或相等）：递归处理右区间 [gt+1, right]
				sortFunc(nums, gt+1, right)
				// 循环继续处理左区间 [left, lt-1]
				right = lt - 1
			}
		}
	}
	// 对整个数组排序
	sortFunc(nums, 0, len(nums)-1)
	return nums
}

// sortPartition 三路划分（荷兰国旗问题）。
// 在 [left, right] 内随机选一个基准，把区间划分成三段：
//
//	nums[left..lt-1] < 基准，nums[lt..gt] == 基准，nums[gt+1..right] > 基准
//
// 返回 lt 和 gt。
func sortPartition(nums []int, left, right int) (int, int) {
	// 随机选基准，避免有序 / 逆序数组每次只切掉一个元素而退化成 O(n²)
	k := left + rand.Intn(right-left+1)
	nums[left], nums[k] = nums[k], nums[left]
	pivot := nums[left]

	// lt 指向「小于」区间的下一个位置，gt 指向「大于」区间的上一个位置，
	// i 逐个扫描尚未分类的元素
	lt, i, gt := left, left, right
	for i <= gt {
		switch {
		case nums[i] < pivot:
			nums[lt], nums[i] = nums[i], nums[lt]
			lt++
			i++
		case nums[i] > pivot:
			nums[i], nums[gt] = nums[gt], nums[i]
			gt--
		default: // nums[i] == pivot
			i++
		}
	}
	return lt, gt
}

// @lc code=end
