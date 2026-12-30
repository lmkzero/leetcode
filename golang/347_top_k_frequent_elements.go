package golang

import "container/heap"

/*
 * @lc app=leetcode.cn id=347 lang=golang
 *
 * [347] Top K Frequent Elements
 *
 * https://leetcode.cn/problems/top-k-frequent-elements/description/
 *
 * algorithms
 * Medium (66.28%)
 * Likes:    2253
 * Dislikes: 0
 * Total Accepted:    1M
 * Total Submissions: 1.6M
 * Testcase Example:  '[1,1,1,2,2,3]\n2'
 *
 * Given an integer array nums and an integer k, return the k most frequent
 * elements. You may return the answer in any order.
 *
 *
 * Example 1:
 *
 *
 * Input: nums = [1,1,1,2,2,3], k = 2
 *
 * Output: [1,2]
 *
 *
 * Example 2:
 *
 *
 * Input: nums = [1], k = 1
 *
 * Output: [1]
 *
 *
 * Example 3:
 *
 *
 * Input: nums = [1,2,1,2,1,2,3,1,3,2], k = 2
 *
 * Output: [1,2]
 *
 *
 *
 * Constraints:
 *
 *
 * 1 <= nums.length <= 10^5
 * -10^4 <= nums[i] <= 10^4
 * k is in the range [1, the number of unique elements in the array].
 * It is guaranteed that the answer is unique.
 *
 *
 *
 * Follow up: Your algorithm's time complexity must be better than O(n log n),
 * where n is the array's size.
 *
 */

// @lc code=start
func topKFrequent(nums []int, k int) []int {
	cnt := map[int]int{}
	for _, x := range nums {
		cnt[x]++
	}
	pq := hp347{}
	for x, c := range cnt {
		heap.Push(&pq, pair347{x, c})
		if pq.Len() > k {
			heap.Pop(&pq)
		}
	}
	ans := make([]int, k)
	for i := 0; i < k; i++ {
		ans[i] = heap.Pop(&pq).(pair347).v
	}
	return ans
}

type pair347 struct{ v, cnt int }
type hp347 []pair347

func (h hp347) Len() int           { return len(h) }
func (h hp347) Less(i, j int) bool { return h[i].cnt < h[j].cnt }
func (h hp347) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hp347) Push(v any)        { *h = append(*h, v.(pair347)) }
func (h *hp347) Pop() any          { a := *h; v := a[len(a)-1]; *h = a[:len(a)-1]; return v }

// @lc code=end
