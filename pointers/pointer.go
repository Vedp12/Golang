package main

import "fmt"

func modifyvaluebyref(num *int){
	*num = *num * 20 
}

func main() {
	// var num int
	num := 2

	// var ptr *int
	ptr := &num

 	fmt.Println("num contains: ", num)
	fmt.Println("pointer contains: ", ptr)
	fmt.Println("Data contains through pointer: ", *ptr)

	value := 30
	modifyvaluebyref(&value)
	fmt.Println("Value contains: ",value)
	fmt.Println("Value pointer: ",&value)
}
