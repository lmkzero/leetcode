package golang

/*
 * @lc app=leetcode.cn id=763 lang=golang
 *
 * [763] Partition Labels
 *
 * https://leetcode.cn/problems/partition-labels/description/
 *
 * algorithms
 * Medium (79.03%)
 * Likes:    1459
 * Dislikes: 0
 * Total Accepted:    587.8K
 * Total Submissions: 743.8K
 * Testcase Example:  '"ababcbacadefegdehijhklij"'
 *
 * You are given a string s. We want to partition the string into as many parts
 * as possible so that each letter appears in at most one part. For example,
 * the string "ababcc" can be partitioned into ["abab", "cc"], but partitions
 * such as ["aba", "bcc"] or ["ab", "ab", "cc"] are invalid.
 *
 * Note that the partition is done so that after concatenating all the parts in
 * order, the resultant string should be s.
 *
 * Return a list of integers representing the size of these parts.
 *
 *
 * Example 1:
 *
 *
 * Input: s = "ababcbacadefegdehijhklij"
 * Output: [9,7,8]
 * Explanation:
 * The partition is "ababcbaca", "defegde", "hijhklij".
 * This is a partition so that each letter appears in at most one part.
 * A partition like "ababcbacadefegde", "hijhklij" is incorrect, because it
 * splits s into less parts.
 *
 *
 * Example 2:
 *
 *
 * Input: s = "eccbbbbdec"
 * Output: [10]
 *
 *
 *
 * Constraints:
 *
 *
 * 1 <= s.length <= 500
 * s consists of lowercase English letters.
 *
 *
 */

// @lc code=start
func partitionLabels(s string) []int {
	m := make(map[byte]int)
	for i, c := range s {
		m[byte(c)] = i
	}
	var result []int
	last := -1
	start := 0
	for i, c := range s {
		if m[byte(c)] > last {
			last = m[byte(c)]
		}
		if i == last {
			result = append(result, i-start+1)
			start = i + 1
		}
	}
	return result
}

// @lc code=end
