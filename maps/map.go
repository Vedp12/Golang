package main

import "fmt"

func main() {
	marks := map[string]int{
		"ved":    82,
		"kayaan": 70,
		"Tux":    70,
		"mayan":  50,
		"nayan":  68,
		"man":    66,
		"as":     80,
	}
	fmt.Println(marks)
	fmt.Println("ved marks: ", marks["ved"])
	fmt.Println("kayaan marks: ", marks["kayaan"])
	fmt.Println("Tux marks: ", marks["tux"])
	delete(marks, "kayaan")
	fmt.Println("updated marks:  ", marks["kayaan"])

	grades, exist := marks["ved"] // If we write a variable like this then 1st it returns its value. 2nd boolean that it exist or not
	fmt.Println("Is ved exist: ", exist)
	fmt.Println("Grade :", grades)

	//Loops
	for index, value := range marks {
		fmt.Printf("%s has marks of %d\n", index, value)
	}
}
