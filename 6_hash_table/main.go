package main

import "fmt"

/*


Why Hash Table?

We’ve seen:

Array/Slice → Fast lookup by index (O(1)), but slow search for a value (O(n)).

LinkedList → Good for sequential insertion/removal, but search is O(n).

Stack/Queue → Follow specific rules (LIFO/FIFO), not general lookup.

👉 Problem: If we want to store key-value pairs (like username → email) and find them quickly, arrays/lists are too slow.


-----------

Definition

A Hash Table (or Hash Map) is a data structure that:

Stores key-value pairs.

Uses a hash function to compute an index (bucket) for each key.

Allows average O(1) insertion, lookup, deletion.


---------


🔹 Real-Life Example

Think of a library catalog:

If books were stored in a list, you’d search each one → slow.

With a hash table, you take the book’s title, run it through a function (like “first letter”), and jump directly to the right shelf → super fast.



Drawback:
HashMap → super-fast lookup, but unordered (no sorted order of keys).
👉 What if we want both fast search AND sorted order?
That’s where Trees come in.


*/

func main() {

	ages := make(map[string]int)

	ages["khan"] = 20
	ages["basit"] = 25
	ages["liaqat"] = 30

	// Lookup
	fmt.Println("Basit age: ", ages["basit"])

	delete(ages, "khan")

	// Iterate
	for name, age := range ages {
		fmt.Println(name, "=>", age)
	}

}

/*

🔹 How it Works Internally

Hash function converts a key (like "Alice") → into an index.

That index tells where to store in an array of buckets.

If two keys land in the same bucket (collision), Go handles it internally (using linked lists or other strategies).

That’s why average case is O(1), but worst-case can be O(n) if too many collisions.

✅ With hash tables, we now have super-fast lookup compared to linked lists or arrays.


*/
