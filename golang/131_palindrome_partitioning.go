package golang

/*
 * @lc app=leetcode.cn id=131 lang=golang
 *
 * [131] Palindrome Partitioning
 *
 * https://leetcode.cn/problems/palindrome-partitioning/description/
 *
 * algorithms
 * Medium (74.99%)
 * Likes:    2281
 * Dislikes: 0
 * Total Accepted:    875.9K
 * Total Submissions: 1.2M
 * Testcase Example:  '"aab"'
 *
 * Given a string s, partition s such that every substring of the partition is
 * a palindrome. Return all possible palindrome partitioning of s.
 *
 *
 * Example 1:
 * Input: s = "aab"
 * Output: [["a","a","b"],["aa","b"]]
 * Example 2:
 * Input: s = "a"
 * Output: [["a"]]
 *
 *
 * Constraints:
 *
 *
 * 1 <= s.length <= 16
 * s contains only lowercase English letters.
 *
 *
 */

// @lc code=start
// palindromePartition 返回字符串 s 的所有回文分割方案。
//
// 整体分两步：
//  1. 区间 DP 预处理 f[i][j]，表示子串 s[i..j] 是否为回文串；
//  2. DFS 回溯枚举切分点：从下标 i 出发，若 s[i..j] 是回文就切一刀，
//     再递归处理剩余后缀 j+1；切完整串时收集一组方案。
func palindromePartition(s string) [][]string {
	n := len(s)

	// f[i][j] 表示 s[i..j] 是否为回文串，只使用上三角部分（i <= j）。
	//
	// 全部初始化为 true 有两个作用：
	//  1. 对角线 f[i][i]：长度为 1 的子串，天然是回文，循环内不会重算；
	//  2. 下三角 f[i][j]（i > j）：代表"空串"（如长度 2 时用到的 f[i+1][i]），
	//     视作回文，使转移方程对长度 1、2 的情况自然成立。
	f := make([][]bool, n)
	for i := range f {
		f[i] = make([]bool, n)
		for j := range f[i] {
			f[i][j] = true
		}
	}

	// 区间 DP，转移方程：
	//
	//	f[i][j] = (s[i] == s[j]) && f[i+1][j-1]
	//
	// 即：首尾字符相同，且去掉首尾后的子串 s[i+1..j-1] 也是回文。
	//
	// 依赖方向：f[i][j] 依赖 f[i+1][j-1]（左下方，行号 +1）。
	// 因此外层 i 必须从 n-1 递减到 0 —— 保证计算第 i 行时，
	// 依赖的第 i+1 行已全部填好。
	// 若改成 i 从 0 开始递增，则 f[i+1][j-1] 尚未计算，读到的仍是
	// 初始值 true，会静默得到错误结果（例如把 "abca" 误判为回文）。
	//
	// 内层 j 从 i+1 开始（跳过已知为回文的对角线）；j 的遍历方向无所谓，
	// 因为 f[i][j] 只依赖其它行，不依赖同一行的其它列。
	for i := n - 1; i >= 0; i-- {
		for j := i + 1; j < n; j++ {
			f[i][j] = s[i] == s[j] && f[i+1][j-1]
		}
	}

	// t   : 当前回溯路径上正在构造的一条分割方案
	// ans : 收集所有合法的完整方案
	t := make([]string, 0)
	ans := make([][]string, 0)

	// dfs(i)：切分后缀 s[i..n-1]，枚举当前第一段的右端点 j。
	var dfs func(int)
	dfs = func(i int) {
		// 边界：已切完整串，保存当前方案。
		// 必须复制一份（append([]string{}, t...)），否则后续回溯修改 t
		// 会污染已收集到 ans 中的切片。
		if i == n {
			ans = append(ans, append([]string{}, t...))
			return
		}

		// 枚举第一段 s[i..j]：
		//   f[i][j] 为真 → 选中该段，递归切分后缀 j+1，返回后撤销选择。
		for j := i; j < n; j++ {
			if f[i][j] {
				t = append(t, s[i:j+1]) // 选择：切出回文段 s[i..j]
				dfs(j + 1)              // 递归：处理剩余后缀
				t = t[:len(t)-1]        // 撤销：回溯恢复现场
			}
		}
	}
	dfs(0)
	return ans
}

// @lc code=end
