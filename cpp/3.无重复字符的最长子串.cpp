/*
 * @lc app=leetcode.cn id=3 lang=cpp
 *
 * [3] 无重复字符的最长子串
 */

#include <algorithm>
#include <string>
#include <unordered_map>

using namespace std;

// @lc code=start
class Solution {
   public:
    int lengthOfLongestSubstring(string s) {
        unordered_map<char, int> m;
        int n = s.size();
        int ans = 0;
        for (int l = 0, r = 0; r < n; r++) {
            auto it = m.find(s[r]);
            if (it != m.end() && it->second >= l) {
                l = it->second + 1;
            }
            ans = max(ans, r - l + 1);
            m[s[r]] = r;
        }
        return ans;
    }
};
// @lc code=end
