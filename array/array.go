package main

import "fmt"

func main() {
	//method 1
	var name [2]string
	name[0] = "Ved"
	name[1] = "kayaan"
	fmt.Println("name:", name)
	// method 2
	var numbers = [2]int{1, 2}
	fmt.Println("numbers:", numbers)

	fmt.Println("Length:", len(numbers))
	fmt.Println("Indexing:", numbers[1])

	var price [5]int
	fmt.Println("price:", price)
	var NameofProduct [5]string
	NameofProduct[0] = "Shirt"
	NameofProduct[1] = "T-Shirt"
	NameofProduct[2] = "Pant"
	fmt.Println("Name of Product:", NameofProduct)
}
