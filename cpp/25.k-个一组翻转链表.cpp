/*
 * @lc app=leetcode.cn id=25 lang=cpp
 *
 * [25] K 个一组翻转链表
 */

#include "define.h"

// @lc code=start
/**
 * Definition for singly-linked list.
 * struct ListNode {
 *     int val;
 *     ListNode *next;
 *     ListNode(int x) : val(x), next(nullptr) {}
 * };
 */
class Solution {
   public:
    ListNode *reverseKGroup(ListNode *head, int k) {
        ListNode dummy(0);
        dummy.next = head;
        ListNode *pre = &dummy;
        while (pre != nullptr) {
            ListNode *tail = pre;
            for (int i = 0; i < k; i++) {
                tail = tail->next;
                if (tail == nullptr) {
                    return dummy.next;
                }
            }
            ListNode *node = pre->next;
            ListNode *next = tail->next;
            tail->next = nullptr;
            pre->next = reverseList(node);
            node->next = next;
            pre = node;
        }
        return dummy.next;
    }

    // 原递归写法
    ListNode *reverseKGroupRecursive(ListNode *head, int k) {
        if (head == nullptr || head->next == nullptr || k < 2) {
            return head;
        }
        ListNode *next_group = head;
        for (int i = 0; i < k; ++i) {
            if (next_group) {
                next_group = next_group->next;
            } else {
                return head;
            }
        }
        // next_group is the head of next group
        // new_next_group is the new head of next group after reversion
        ListNode *new_next_group = reverseKGroupRecursive(next_group, k);
        ListNode *prev = nullptr, *cur = head;
        while (cur != next_group) {
            ListNode *next = cur->next;
            cur->next = prev ? prev : new_next_group;
            prev = cur;
            cur = next;
        }
        return prev;
    }

   private:
    ListNode *reverseList(ListNode *head) {
        ListNode dummy(0);
        ListNode *cur = head;
        while (cur != nullptr) {
            ListNode *next = cur->next;
            cur->next = dummy.next;
            dummy.next = cur;
            cur = next;
        }
        return dummy.next;
    }
};
// @lc code=end
