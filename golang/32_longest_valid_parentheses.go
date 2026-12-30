package golang

func longestValidParentheses(s string) int {
	ans := 0
	stack := make([]int, 0, len(s))
	stack = append(stack, -1)
	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			stack = append(stack, i)
		} else {
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				stack = append(stack, i)
			} else {
				ans = max(ans, i-stack[len(stack)-1])
			}
		}
	}
	return ans
}

func longestValidParenthesesDP(s string) int {
	ans := 0
	n := len(s)
	dp := make([]int, n+1)
	for i := 2; i <= n; i++ {
		if s[i-1] == '(' {
			continue
		}
		if s[i-2] == '(' {
			dp[i] = dp[i-2] + 2
			ans = max(ans, dp[i])
			continue
		}
		if j := i - dp[i-1] - 1; j > 0 && s[j-1] == '(' {
			dp[i] = dp[i-1] + 2 + dp[j-1]
			ans = max(ans, dp[i])
			continue
		}
	}
	return ans
}
