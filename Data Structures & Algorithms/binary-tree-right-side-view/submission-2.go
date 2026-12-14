/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func rightSideView(root *TreeNode) []int {
    if root == nil {
		return []int{}
	}
	queue := []*TreeNode{root}
	res := []int{}
	for len(queue) > 0 {
		lnt := len(queue)
		r := queue[0].Val
		for i:=0;i<lnt;i++ {
			node := queue[0]
			queue = queue[1:]
			if node.Left != nil {
				queue = append(queue,node.Left)
			}
			if node.Right != nil {
				queue = append(queue,node.Right)
			}
			r = node.Val
		}
		res = append (res, r)
	}
	return res
}
