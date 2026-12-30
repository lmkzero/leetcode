package golang

import "math"

/*
 * @lc app=leetcode.cn id=279 lang=golang
 *
 * [279] Perfect Squares
 *
 * https://leetcode.cn/problems/perfect-squares/description/
 *
 * algorithms
 * Medium (68.24%)
 * Likes:    2412
 * Dislikes: 0
 * Total Accepted:    1.1M
 * Total Submissions: 1.6M
 * Testcase Example:  '12'
 *
 * Given an integer n, return the least number of perfect square numbers that
 * sum to n.
 *
 * A perfect square is an integer that is the square of an integer; in other
 * words, it is the product of some integer with itself. For example, 1, 4, 9,
 * and 16 are perfect squares while 3 and 11 are not.
 *
 *
 * Example 1:
 *
 *
 * Input: n = 12
 * Output: 3
 * Explanation: 12 = 4 + 4 + 4.
 *
 *
 * Example 2:
 *
 *
 * Input: n = 13
 * Output: 2
 * Explanation: 13 = 4 + 9.
 *
 *
 *
 * Constraints:
 *
 *
 * 1 <= n <= 10^4
 *
 *
 */

// @lc code=start
func numSquares(n int) int {
	m := int(math.Sqrt(float64(n)))
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
		for j := range dp[i] {
			dp[i][j] = math.MaxInt
		}
	}
	dp[0][0] = 0
	for i := 1; i <= m; i++ {
		square := i * i
		for j := 0; j <= n; j++ {
			dp[i][j] = dp[i-1][j]
			if j >= square {
				dp[i][j] = min(dp[i][j], dp[i][j-square]+1)
			}
		}
	}
	return dp[m][n]
}

// @lc code=end
