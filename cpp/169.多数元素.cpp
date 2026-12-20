/*
 * @lc app=leetcode.cn id=169 lang=cpp
 *
 * [169] 多数元素
 */

#include <unordered_map>
#include <vector>

using namespace std;

// @lc code=start
class Solution {
   public:
    int majorityElement(vector<int>& nums) {
        int res;
        unordered_map<int, int> map;
        for (auto i : nums) {
            if (map.find(i) == map.end()) {
                map.emplace(i, 1);
            } else {
                map.at(i) = map.at(i) + 1;
            }
        }
        for (auto i : map) {
            if (i.second > nums.size() / 2) {
                res = i.first;
            }
        }
        return res;
    }
    int majorityElementNew(vector<int>& nums) {
        int candidate = -1;
        int count = 0;
        for (int num : nums) {
            if (count == 0) {
                candidate = num;
                count = 1;
                continue;
            }
            if (num == candidate) {
                ++count;
            } else {
                --count;
            }
        }
        return candidate;
    }
};
// @lc code=end
