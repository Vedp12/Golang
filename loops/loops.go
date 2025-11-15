package main

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		println("no:", i)
	}
	// Format: for index, value := range collection { code block }
	//numbers := []int{1, 2, 3, 4, 5}
	//for index, value := range numbers {
	//	fmt.Printf("Index: %d, Value: %d\n", index+1, value)
	//}
	txt := "Hello World"
	for _, char := range txt {
		fmt.Printf("%c\n", char)
	}
}
