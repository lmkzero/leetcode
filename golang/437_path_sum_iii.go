package golang

/*
 * @lc app=leetcode.cn id=437 lang=golang
 *
 * [437] Path Sum III
 *
 * https://leetcode.cn/problems/path-sum-iii/description/
 *
 * algorithms
 * Medium (49.62%)
 * Likes:    2391
 * Dislikes: 0
 * Total Accepted:    724K
 * Total Submissions: 1.5M
 * Testcase Example:  '[10,5,-3,3,2,null,11,3,-2,null,1]\n8'
 *
 * Given the root of a binary tree and an integer targetSum, return the number
 * of paths where the sum of the values along the path equals targetSum.
 *
 * The path does not need to start or end at the root or a leaf, but it must go
 * downwards (i.e., traveling only from parent nodes to child nodes).
 *
 *
 * Example 1:
 *
 *
 * Input: root = [10,5,-3,3,2,null,11,3,-2,null,1], targetSum = 8
 * Output: 3
 * Explanation: The paths that sum to 8 are shown.
 *
 *
 * Example 2:
 *
 *
 * Input: root = [5,4,8,11,null,13,4,7,2,null,null,5,1], targetSum = 22
 * Output: 3
 *
 *
 *
 * Constraints:
 *
 *
 * The number of nodes in the tree is in the range [0, 1000].
 * -10^9 <= Node.val <= 10^9
 * -1000 <= targetSum <= 1000
 *
 *
 */

// @lc code=start
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func pathSum(root *TreeNode, targetSum int) int {
	cnt := map[int]int{0: 1}         // 前缀和 → 出现次数；0:1 是虚拟根父节点
	var dfs func(*TreeNode, int) int // 先声明后赋值：函数体里要递归引用自己
	dfs = func(node *TreeNode, sum int) int {
		if node == nil {
			return 0
		}
		sum += node.Val             // sum 现在是「根 → node」的前缀和
		res := cnt[sum-targetSum]   // ★ 以 node 结尾的合法路径条数
		cnt[sum]++                  // node 加入当前链
		res += dfs(node.Left, sum)  // 左子树
		res += dfs(node.Right, sum) // 右子树
		cnt[sum]--                  // ★ 回溯：node 离开当前链
		return res
	}
	return dfs(root, 0)
}

// @lc code=end
