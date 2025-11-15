package main

import (
	"fmt"
)

func main() {
	numbers := []int{1, 2, 3, 4, 5}

	fmt.Println("Numbers:", numbers)
	fmt.Println("Length of number: ", len(numbers))
	fmt.Printf("Type of numbers: %T\n", numbers)
	fmt.Println("Capacity", cap(numbers))

	var numbers1 = make([]int, 3, 20)
	numbers1 = append(numbers1, 5)
	fmt.Println("numbers1:", numbers1)
}
