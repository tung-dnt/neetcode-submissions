/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
type Node struct {
	n *TreeNode
	prevMax int
}
func goodNodes(root *TreeNode) int {
    if root == nil {
		return 0
	}
	count := 0 
	q := []*Node{&Node{root, root.Val}}
	for len(q) > 0 {
		lht := len(q)
		for i:=0; i<lht; i++ {
			n := q[0]
			q = q[1:]
			max := n.prevMax
			if n.n.Val >= max {
				count++
				max = n.n.Val
			}
			if n.n.Left != nil {
				q = append(q, &Node{n.n.Left, max})
			}
			if n.n.Right != nil {
				q = append(q, &Node{n.n.Right, max})
			}
			
		}
	}
	return count
}
