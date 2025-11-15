package main

import "fmt"

func simplefunc() {
	fmt.Println("This is a simple function")
}

// Method 1
func add1(a, b int) int {
	return a + b
}

// Method 2
func add2(a, b int) (result int) {
	result = a + b
	return
}

// Main function
func main() {
	fmt.Println("This is main function ")
	simplefunc()
	ans1, ans2 := add1(1, 2), add2(2, 3)
	fmt.Println(ans1, ans2)
}
