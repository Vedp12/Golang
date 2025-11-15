package main

import "fmt"

func main() {
	day := 3
	switch day {
	case 1:
		fmt.Println("A")
	case 2:
		fmt.Println("B")
	case 3:
		fmt.Println("C")
	default:
		fmt.Println("D")
	}
	days := "sunday"
	switch days {
	case "monday":
		fmt.Println("starting day of week")
	case "saturday", "sunday":
		fmt.Println("weekend")
	default:
		fmt.Println("week days")
	}
}
