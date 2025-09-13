package main

import "fmt"

/*

1. Why do we need Stack?

With array/slice, you can insert/remove anywhere, but it can get messy.

With linked list, you can insert at head/tail, but traversal is needed for some operations.

👉 Sometimes, we just need a restricted structure:

Add/remove only at one end (the “top”).

This is a stack.



2. Definition

A Stack is a data structure that follows LIFO principle:
👉 Last In, First Out

The last element you put in is the first one you get out.

Example in real life:

A stack of plates 🍽️

You put a plate on top (Push).

You remove a plate from the top (Pop).



3. Main Operations

Push(x) → Add element x on top.

Pop() → Remove and return the top element.

Peek() → Just check the top element without removing.

IsEmpty() → Check if stack has elements.




5. Complexity

Push → O(1)

Pop → O(1)

Peek → O(1)

IsEmpty → O(1)

👉 Very efficient, but limited because you can only access the top.



6. Where is Stack used?

Undo/Redo in editors

Browser history (Back button)

Expression evaluation (parsing math equations)

Function calls in recursion → Go runtime uses a call stack internally

*/

type Stack struct {
	items []int
}

func (s *Stack) Push(val int) {
	s.items = append(s.items, val)
}

func (s *Stack) Pop() int {
	if len(s.items) == 0 {
		fmt.Println("Stack is empty")
		return -1
	}

	top := s.items[len(s.items)-1]

	s.items = s.items[:len(s.items)-1]

	return top
}

func (s *Stack) Peek() int {

	if len(s.items) == 0 {
		fmt.Println("Stack is empty")
		return -1
	}

	return s.items[len(s.items)-1]

}

func (s *Stack) Empty() bool {
	return len(s.items) == 0
}

func main() {

	stack := Stack{}

	stack.Push(10)
	stack.Push(20)
	stack.Push(30)
	stack.Pop()
	fmt.Println("Stack", stack.items)

}
