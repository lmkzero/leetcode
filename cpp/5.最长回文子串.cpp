/*
 * @lc app=leetcode.cn id=5 lang=cpp
 *
 * [5] 最长回文子串
 */

#include <string>
#include <vector>

using namespace std;

// @lc code=start
class Solution {
   public:
    string longestPalindrome(string s) {
        int n = s.size();
        if (n < 2) {
            return s;
        }
        int maxLen = 1;
        int begin = 0;
        // 初始化：长度为1的子串都是回文串
        vector<vector<bool>> dp(n, vector<bool>(n, false));
        for (int i = 0; i < n; i++) {
            dp[i][i] = true;
        }
        // 枚举子串长度len
        for (int len = 2; len <= n; len++) {
            // 枚举左边界left
            for (int left = 0; left < n; left++) {
                int right = left + len - 1;  // 右边界
                if (right >= n) {
                    break;
                }
                if (s[left] != s[right]) {
                    dp[left][right] = false;
                } else {
                    if (right - left < 3) {
                        dp[left][right] = true;
                    } else {
                        dp[left][right] = dp[left + 1][right - 1];
                    }
                }
                // 记录最大长度
                if (dp[left][right] && right - left + 1 > maxLen) {
                    maxLen = right - left + 1;
                    begin = left;
                }
            }
        }
        return s.substr(begin, maxLen);
    }
};
// @lc code=end