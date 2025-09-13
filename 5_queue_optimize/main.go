package main

import "fmt"

/*

Optimized Queue using Linked List
1. Problem with Slice Queue

In the slice version:

q.items = q.items[1:]


This removes the first element, but Go has to shift all remaining elements → O(n).
That’s inefficient if the queue is big.

👉 Solution: Use a Linked List Queue with head & tail pointers.

2. Definition

Each Node stores:

value

pointer to next node

Queue keeps track of:

head → first element (front)

tail → last element (back)

This way:

Enqueue → add at tail in O(1).

Dequeue → remove at head in O(1).

*/

// Node for linked list
type Node struct {
	value int
	next  *Node
}

// Queue using linked list
type Queue struct {
	head *Node
	tail *Node
}

// Enqueue -> O(1)
func (q *Queue) Enqueue(val int) {
	newNode := &Node{value: val}
	if q.tail == nil { // empty queue
		q.head = newNode
		q.tail = newNode
	} else {
		q.tail.next = newNode
		q.tail = newNode
	}
}

// Dequeue -> O(1)
func (q *Queue) Dequeue() int {
	if q.head == nil {
		fmt.Println("Queue is empty")
		return -1
	}
	front := q.head.value
	q.head = q.head.next
	if q.head == nil { // queue became empty
		q.tail = nil
	}
	return front
}

// Peek -> O(1)
func (q *Queue) Peek() int {
	if q.head == nil {
		fmt.Println("Queue is empty")
		return -1
	}
	return q.head.value
}

// IsEmpty -> O(1)
func (q *Queue) IsEmpty() bool {
	return q.head == nil
}

func main() {
	q := Queue{}

	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)

	fmt.Println("Peek:", q.Peek())       // 10
	fmt.Println("Dequeue:", q.Dequeue()) // 10
	fmt.Println("Dequeue:", q.Dequeue()) // 20
	fmt.Println("Dequeue:", q.Dequeue()) // 30
	fmt.Println("IsEmpty:", q.IsEmpty()) // true
}
