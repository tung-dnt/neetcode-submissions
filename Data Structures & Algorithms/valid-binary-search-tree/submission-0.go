/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
	return valid(root, math.MinInt64, math.MaxInt64)
}

func valid(node *TreeNode, min, max int64) bool {
	if node == nil {
		return true
	}
	val := int64(node.Val)
	if val >= max || val <= min {
		return false
	}
	return valid(node.Left, min, val) && valid(node.Right, val, max)
}
