package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func main() {
	fmt.Println("starting of the program")
	data := add(3, 4)
	fmt.Println("Data :",data)
	defer fmt.Println("Middle of the program")
	fmt.Println("End of the program")
}
