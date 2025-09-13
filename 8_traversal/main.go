package main

import "fmt"

/*
🌳 What is a tree traversal?

A traversal is just a rule for visiting every node in a tree exactly once.
Different rules give different orders, and each order is useful for different tasks.

Two big families:

DFS (Depth-First Search) – go deep before you go wide

Inorder (Left → Root → Right)

Preorder (Root → Left → Right)

Postorder (Left → Right → Root)

BFS (Breadth-First Search / Level Order) – visit level by level using a queue


---------------------------


🤔 Why do we use different traversals?

Inorder (BST only): visits nodes in sorted order.
Great for printing a BST sorted, exporting sorted values, range queries.

Preorder: visits parent before children.
Great for copying a tree or serializing it (you see structure from roots down).

Postorder: children before parent.
Great for deleting a tree safely or evaluating expression trees.

BFS (Level Order): visits by levels.
Great for shortest path (unweighted) in trees, finding width/level-wise stats, or problems that care about proximity to root.

Complexity: All traversals visit each node once → O(n) time.
Space:

DFS recursion stack = O(h) (tree height; worst-case O(n), best balanced O(log n)).

BFS queue = up to O(w) (max nodes on any level).


---------------

🧠 Tiny example tree we’ll use

We’ll build this BST by inserting: 10, 5, 15, 3, 7, 12, 18

        10
      /    \
     5      15
    / \    /  \
   3   7  12  18


Inorder: 3 5 7 10 12 15 18 (sorted ✅)

Preorder: 10 5 3 7 15 12 18

Postorder: 3 7 5 12 18 15 10

Level order (BFS): 10 5 15 3 7 12 18

*/

type Node struct {
	value int
	left  *Node
	right *Node
}

func insert(root *Node, val int) *Node {

	if root == nil {
		return &Node{value: val}
	}

	if val < root.value {
		root.left = insert(root.left, val)
	} else {
		root.right = insert(root.right, val)
	}

	return root

}

func inorder(root *Node) {
	if root == nil { // nothing to do at an empty subtree
		return
	}
	inorder(root.left)         // 1) visit the entire left subtree first
	fmt.Print(root.value, " ") // 2) then visit this node
	inorder(root.right)        // 3) finally visit the entire right subtree
}

// preorder prints nodes in "Root → Left → Right" order.
// Useful for copying/serializing tree structure top-down.
func preorder(root *Node) {
	if root == nil {
		return
	}
	fmt.Print(root.value, " ") // 1) visit this node first
	preorder(root.left)        // 2) then its left subtree
	preorder(root.right)       // 3) then its right subtree
}

// postorder prints nodes in "Left → Right → Root" order.
// Useful when you must process children before parent (e.g., deletion, expression eval).
func postorder(root *Node) {
	if root == nil {
		return
	}
	postorder(root.left)       // 1) process entire left subtree
	postorder(root.right)      // 2) then right subtree
	fmt.Print(root.value, " ") // 3) finally this node
}

// --- BFS needs a queue ---

// simple queue for *Node using a slice
type Queue struct{ items []*Node }

// Enqueue adds to the back (tail)
func (q *Queue) Enqueue(n *Node) {
	q.items = append(q.items, n) // put new item at the end
}

// Dequeue removes from the front (head) and returns it
func (q *Queue) Dequeue() *Node {
	if len(q.items) == 0 { // empty queue guard
		return nil
	}
	front := q.items[0]   // take the front element
	q.items = q.items[1:] // drop it from the slice (shrink from front)
	return front
}

// IsEmpty checks if queue has no items
func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

// levelOrder (BFS) prints nodes level by level using a queue.
func levelOrder(root *Node) {
	if root == nil { // empty tree → nothing to print
		return
	}
	var q Queue     // create an empty queue
	q.Enqueue(root) // start by enqueuing the root (level 0)

	for !q.IsEmpty() { // while there are nodes waiting to be visited
		node := q.Dequeue()        // take the next node from the front
		fmt.Print(node.value, " ") // "visit" it (print)

		if node.left != nil { // enqueue left child if exists
			q.Enqueue(node.left)
		}
		if node.right != nil { // enqueue right child if exists
			q.Enqueue(node.right)
		}
	}
}

func main() {

	// Build the exact tree shown above:
	var root *Node
	for _, v := range []int{10, 5, 15, 3, 7, 12, 18} {
		root = insert(root, v) // keep reassigning root to handle the first insertion
	}

	fmt.Print("Inorder (L,Root,R):   ")
	inorder(root)
	fmt.Println()

	fmt.Print("Preorder (Root,L,R):  ")
	preorder(root)
	fmt.Println()

	fmt.Print("Postorder (L,R,Root): ")
	postorder(root)
	fmt.Println()

	fmt.Print("Level order (BFS):    ")
	levelOrder(root)
	fmt.Println()

}
