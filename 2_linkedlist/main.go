

/*
What problem are we solving?

With arrays/slices, elements are stored in contiguous memory.

Problem:

Fixed size arrays → can’t grow/shrink.

Slices are dynamic, but resizing may copy the entire array behind the scenes.

Insert/Delete in middle of a slice → costly (O(n)) because shifting elements is required.

👉 To overcome this, we use a Linked List.

2. Definition

A Linked List is a data structure where:

Data is stored in nodes.

Each node contains:

The value (data)

A next pointer → reference to the next node.

Unlike arrays, elements are not stored together in memory.

They are connected using pointers.


3. Types of Linked Lists

Singly Linked List → each node points to the next node.

Doubly Linked List → each node points to both next and previous nodes.

Circular Linked List → last node points back to the first node.

👉 We’ll start with Singly Linked List (simplest).



7. Complexity Analysis

Insert at Beginning → O(1)

Insert at End → O(n) (need to traverse)

Search → O(n)

Delete → O(n)

👉 Compared to slices:

Insertion at beginning is much faster in linked list (O(1) vs O(n)).

But random access is slower in linked list (O(n) vs O(1) for slice).



*/

package main

import "fmt"

type Node struct {
	value int
	next  *Node
}

type LinkedList struct {
	head *Node
}

// InsertAtEnd adds a new node at the end of the list
// Time Complexity: O(n) → need to traverse the whole list to reach the end
// Space Complexity: O(1) → only one new node is created, no extra memory used apart from it
func (l *LinkedList) InsertAtEnd(val int) {
	newNode := &Node{value: val}
	if l.head == nil {
		l.head = newNode
	} else {
		temp := l.head
		for temp.next != nil {
			temp = temp.next
		}
		temp.next = newNode
	}
}

// InsertAtBeginning adds a new node at the head of the list
// Time Complexity: O(1) → directly insert at head
// Space Complexity: O(1) → only one new node is created
func (l *LinkedList) InsertAtBeginning(val int) {
	newNode := &Node{value: val}
	newNode.next = l.head
	l.head = newNode
}

// Display prints all elements in the list
// Time Complexity: O(n) → must visit each node once
// Space Complexity: O(1) → only uses a single pointer temp, no extra storage
func (l *LinkedList) Display() {
	temp := l.head
	for temp != nil {
		fmt.Println(temp.value, " => ")
		temp = temp.next
	}
	fmt.Println("nil")
}

// InsertAfter inserts a new node after the first occurrence of `target`
// Time Complexity: O(n) → may need to traverse up to n nodes
// Space Complexity: O(1) → only one new node is created
func (l *LinkedList) InsertAfter(target int, val int) {
	temp := l.head
	for temp != nil && temp.value != target {
		temp = temp.next
	}

	if temp != nil {
		newNode := &Node{value: val}
		newNode.next = temp.next
		temp.next = newNode
	}
}

// Delete removes the first occurrence of val from the list
// Time Complexity: O(n) → may need to traverse the whole list
// Space Complexity: O(1) → only a few pointers used, no extra memory proportional to n
func (l *LinkedList) Delete(val int) {
	// Case 1: Empty list
	if l.head == nil {
		return
	}

	// Case 2: The value is at the head
	if l.head.value == val {
		l.head = l.head.next
		return
	}

	// Case 3: Search in the rest of the list
	temp := l.head
	for temp != nil && temp.next != nil && temp.next.value != val {
		temp = temp.next
	}

	if temp.next != nil {
		temp.next = temp.next.next
	}
}

// Search checks if a value exists in the list
// Time Complexity: O(n) → may have to check all n nodes
// Space Complexity: O(1) → only uses a single pointer temp
func (l *LinkedList) Search(val int) bool {
	temp := l.head
	for temp != nil {
		if temp.value == val {
			return true
		}
		temp = temp.next
	}
	return false
}

func main() {
	list := LinkedList{}
	list.InsertAtEnd(10)       // O(n), but here it's O(1) since list empty
	list.InsertAtEnd(20)       // O(n)
	list.InsertAtEnd(30)       // O(n)

	list.InsertAtBeginning(100) // O(1)
	list.InsertAfter(20, 25)    // O(n)

	// list.Delete(30)           // O(n)
	fmt.Println("Search 25:", list.Search(25)) // O(n)
	fmt.Println("Search 40:", list.Search(40)) // O(n)
	list.Display() // O(n)
}

