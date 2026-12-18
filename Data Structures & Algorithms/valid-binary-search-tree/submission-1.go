/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
	return isValid(root, math.MinInt64, math.MaxInt64)
}

func isValid(node *TreeNode, min, max int64) bool {
	if node == nil {
		return true
	}
	val := int64(node.Val)
	if val <= min || val >= max {
		return false
	}
	return isValid(node.Left, min, val) && isValid(node.Right, val, max)
}
