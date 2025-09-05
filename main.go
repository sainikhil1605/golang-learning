package main

// Fmt is imported to use the Println function
import "fmt"

func main() {
	fmt.Println("Hello, World!")
	const name, age = "Alice", 30
	fmt.Printf("%s is %d years old.\n", name, age)
	fmt.Println(`This is a raw string literal.`)
}
