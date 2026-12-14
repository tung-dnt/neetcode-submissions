/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func goodNodes(root *TreeNode) int {
    if root == nil {
		return 0
	}
	var dfs func(*TreeNode, int) int
	dfs = func (n *TreeNode, max int) int {
		if n == nil {
			return 0
		}
		res := 0
		if n.Val >= max {
			res = 1
			max = n.Val
		}
		res += dfs(n.Left, max)
		res += dfs(n.Right, max)
		return res
	}
	return dfs(root,root.Val)
}
