package main

/*

A Tree is a hierarchical data structure made of nodes:

Each node has a value.

Each node may have children.

Top node is called the root.

Nodes with no children are called leaves.

--------

🔹 Binary Tree

A Binary Tree is a tree where each node has at most 2 children:

Left child

Right child

🔹 Binary Search Tree (BST)

A special binary tree where:

Left child < Parent

Right child > Parent

This rule makes searching efficient (O(log n)).


*/

import "fmt"

// Node structure
type Node struct {
	value int
	left  *Node
	right *Node
}

// Insert into BST
func insert(root *Node, value int) *Node {
	if root == nil {
		return &Node{value: value}
	}
	if value < root.value {
		root.left = insert(root.left, value)
	} else {
		root.right = insert(root.right, value)
	}
	return root
}

// Search in BST
func search(root *Node, value int) bool {
	if root == nil {
		return false
	}
	if root.value == value {
		return true
	}
	if value < root.value {
		return search(root.left, value)
	}
	return search(root.right, value)
}

func main() {
	var root *Node
	root = insert(root, 10)
	insert(root, 5)
	insert(root, 15)
	insert(root, 3)
	insert(root, 7)

	fmt.Println(search(root, 7))  // true
	fmt.Println(search(root, 20)) // false
}
