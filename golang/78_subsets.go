package golang

func subsets(nums []int) [][]int {
	res := [][]int{}
	subset := []int{}
	var dfs func(int)
	dfs = func(n int) { // n = 本次可以选择的起始下标
		res = append(res, append([]int{}, subset...)) // 每进入一个节点，当前 subset 就是一个答案
		for i := n; i < len(nums); i++ {
			subset = append(subset, nums[i]) // 选 nums[i]
			dfs(i + 1)                       // 只能从 i+1 往后选，保证不重复
			subset = subset[:len(subset)-1]  // 回溯，撤销选择
		}
	}
	dfs(0)
	return res
}

func subsetsV2(nums []int) (ans [][]int) {
	set := []int{}
	var dfs func(int)
	dfs = func(cur int) { // cur = 当前正在做决定的下标
		if cur == len(nums) { // 所有元素都决定完了，是一个叶子
			ans = append(ans, append([]int(nil), set...))
			return
		}
		set = append(set, nums[cur]) // 分支 1：选 nums[cur]
		dfs(cur + 1)
		set = set[:len(set)-1] // 撤销
		dfs(cur + 1)           // 分支 2：不选 nums[cur]
	}
	dfs(0)
	return
}
