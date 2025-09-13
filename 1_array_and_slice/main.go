package main

import "fmt"

func main() {
	// Array with fixed size
	// Time: O(1) for assignment (direct index access)
	// Space: O(n) → array of size 5 allocated, even if not fully used
	var arr [5]int
	arr[0] = 10 // O(1)
	arr[1] = 20 // O(1)
	fmt.Println("Array", arr) // O(n) to print all elements

	// Array with initialization
	// Time: O(1) for each assignment
	// Space: O(3) → fixed size 3
	nums := [3]int{1, 2, 3}
	fmt.Println("Nums", nums)

	// Slice without size
	// Time: O(1) for creation (just header + pointer to backing array)
	// Space: O(n) for elements (n = 5 here) + O(1) slice header
	slice := []int{10, 20, 30, 40, 50}
	fmt.Println("Slice:", slice)

	// Append elements
	// Time: Amortized (mtlb agr slot me jaga hai tu O(1) or nhi hai tu O(n) es liay we call it Amortized ) O(1) per append, but O(n) when resize occurs
	// Space: O(n) total (new array may be allocated + old copied over)
	slice = append(slice, 4, 5, 6, 7, 8, 9, 12)
	fmt.Println("After append:", slice)

	// Length & Capacity
	// Time: O(1) → len() and cap() are just struct field lookups
	// Space: O(1) (no extra memory allocated here)
	fmt.Println("Length:", len(slice))
	fmt.Println("Capacity:", cap(slice))
}
