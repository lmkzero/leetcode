package golang

/*
 * @lc app=leetcode.cn id=118 lang=golang
 *
 * [118] Pascal's Triangle
 *
 * https://leetcode.cn/problems/pascals-triangle/description/
 *
 * algorithms
 * Easy (77.82%)
 * Likes:    1404
 * Dislikes: 0
 * Total Accepted:    950.5K
 * Total Submissions: 1.2M
 * Testcase Example:  '5'
 *
 * You are given an integer numRows.
 *
 * Return the first numRows of Pascal's triangle.
 *
 * In Pascal's triangle, each number is the sum of the two numbers directly
 * above it and the first and last number on each row must be equal to 1, as
 * shown below:
 *
 *
 * Example 1:
 * Input: numRows = 5
 * Output: [[1],[1,1],[1,2,1],[1,3,3,1],[1,4,6,4,1]]
 * Example 2:
 * Input: numRows = 1
 * Output: [[1]]
 *
 *
 * Constraints:
 *
 *
 * 1 <= numRows <= 30
 *
 *
 */

// @lc code=start
func generate(numRows int) [][]int {
	triangle := [][]int{{1}}
	for i := 0; i < numRows-1; i++ {
		g := []int{1}
		for j := 0; j < len(triangle[i])-1; j++ {
			g = append(g, triangle[i][j]+triangle[i][j+1])
		}
		g = append(g, 1)
		triangle = append(triangle, g)
	}
	return triangle
}

// @lc code=end
