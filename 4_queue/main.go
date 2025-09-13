package main

import "fmt"

/*
1. Why do we need a Queue?

With Stack, we worked on Last In, First Out (LIFO).

But sometimes we need First In, First Out (FIFO).

Example:

People waiting in line 👥 → the first person in is served first.

Printers 🖨️ → jobs are processed in the order they come.

👉 This is where we use a Queue.


2. Definition

A Queue is a linear data structure that follows FIFO (First In, First Out).

Operations:

Enqueue(x) → Add element at the back (like joining a line).

Dequeue() → Remove element from the front (the first person leaves).

Peek() → Look at the front element without removing.

IsEmpty() → Check if the queue is empty.


*/

type Queue struct {
	items []int
}

func (q *Queue) Enqueue(val int) {

	q.items = append(q.items, val)

}

func (q *Queue) Dequeue() int {

	if len(q.items) == 0 {
		fmt.Println("Queue is empty")
		return -1
	}

	front := q.items[0]

	q.items = q.items[:1]

	return front

}

// Peek -> look at front element
func (q *Queue) Peek() int {
	if len(q.items) == 0 {
		fmt.Println("Queue is empty")
		return -1
	}
	return q.items[0]
}

// IsEmpty -> check if queue has elements
func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

func main() {
	q := Queue{}

	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)

	fmt.Println("Queue:", q.items) // [10 20 30]

	fmt.Println("Peek:", q.Peek())         // 10
	fmt.Println("Dequeue:", q.Dequeue())   // 10
	fmt.Println("After Dequeue:", q.items) // [20 30]

	fmt.Println("IsEmpty:", q.IsEmpty()) // false
}

/*
4. Complexity

Enqueue → O(1) (append at end).

Dequeue → O(n) (because slicing removes the first element and shifts everything).

👉 ⚠️ Note: This is less efficient than Stack.
That’s why sometimes we use linked list or two stacks to build an efficient Queue.

5. Real Life Uses of Queue

Task scheduling (OS process queues 🖥️)

Handling requests in web servers 🌐

Message queues (Kafka, RabbitMQ, etc.)

Order processing in e-commerce 🛒

*/
