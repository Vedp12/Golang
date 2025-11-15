package main

import (
	"fmt"
	"strconv"
)

func main() {

	num1 := 42
	fmt.Println("Number is :", num1)
	fmt.Printf("Type is %T\n", num1)

	//! data conversion
	//TODO: Int to float
	data := float64(num1)
	fmt.Println("Float is :", data)
	fmt.Printf("Type is %T\n", data)

	//TODO Int to string
	num := 55
	str := strconv.Itoa(num)
	fmt.Println("String is :", str)
	fmt.Printf("Type is %T\n", str)

	//TODO String to int

	num_str := "123456"
	num_int, _ := strconv.Atoi(num_str)
	fmt.Println("Number is :", num_int)

	//TODO String to float

	numf_str := "3.32"
	num_float, _ := strconv.ParseFloat(numf_str,64) //? 64 is consider as bit
	fmt.Println("Float is :", num_float)

}
