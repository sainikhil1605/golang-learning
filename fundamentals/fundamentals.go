package main

import "fmt"

func main() {
	// use var for zero value
	var k int
	a := 42
	fmt.Println(a)
	b, c, d := 1, 2, 3
	fmt.Print(b, c, d)
	fmt.Print(k)
	var k1 float64 = 3.14
	fmt.Print(k1)
	// Error cannot use k (variable of type float64) as int value
	// var m float32 = k
	// Type conversion
	var m float32 = float32(k1)
	fmt.Println(m)
	//:= operator can only be used inside functions
	// Scope is only inside the function
	n := 3.14
	fmt.Println(n)
	// multiple assignment

}
