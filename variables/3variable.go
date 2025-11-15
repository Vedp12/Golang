package main

import "fmt"

func main() {
	var Num int16 = 32767
	var Name string = "Ved"
	fmt.Println(Num)
	fmt.Println(Name)

	//! Shorthend methods
	MyVar := "Hello"
	fmt.Println(MyVar)
	//! and more Shorthend methods
	MyVar1, MyVar2 := "Hello", "World"
	fmt.Println(MyVar1, MyVar2)
	//! Add of two different data types of numbers
	const num1 int16 = 90
	const num2 float32 = 90.32

	fmt.Println(float32(num1) + num2)
}

//^ For more check ' https://www.geeksforgeeks.org/go-language/data-types-in-go/ '
