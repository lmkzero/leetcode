/*
 * @lc app=leetcode.cn id=206 lang=cpp
 *
 * [206] 反转链表
 */

// @lc code=start
/**
 * Definition for singly-linked list.
 * struct ListNode {
 *     int val;
 *     ListNode *next;
 *     ListNode(int x) : val(x), next(NULL) {}
 * };
 */

#include "define.h"

class Solution {
   public:
    ListNode* reverseList(ListNode* head) {
        ListNode dummy(0);
        ListNode* cur = head;
        while (cur != nullptr) {
            ListNode* next = cur->next;
            cur->next = dummy.next;
            dummy.next = cur;
            cur = next;
        }
        return dummy.next;
    }
};
// @lc code=end
