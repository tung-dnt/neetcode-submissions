/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func kthSmallest(root *TreeNode, k int) int {
	res := -1
	var dfs func(*TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil || k == 0 {return}
		dfs(node.Left)
		if k == 0 {return}
		k--
		if k == 0 {
			res = node.Val
		} else {
			dfs(node.Right)
		}
	}
	dfs(root)
	return res
}
