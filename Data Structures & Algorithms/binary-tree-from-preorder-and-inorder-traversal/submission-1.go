/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */


func buildTree(preorder []int, inorder []int) *TreeNode {
	if len(preorder)==0 || len(inorder)==0 {
		return nil
	}
	root := &TreeNode{Val:preorder[0]}
	rIdx := slices.Index(inorder, root.Val)
	root.Left = buildTree(preorder[1:rIdx+1],inorder[:rIdx])
	root.Right = buildTree(preorder[rIdx+1:],inorder[rIdx+1:])
	return root
}