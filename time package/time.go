package main

import (
	"fmt"
	"time"
)

func main() {
	current_time := time.Now()
	fmt.Println("current time:", current_time)
	fmt.Printf("Type of current_time: %T\n", current_time)

	//! Formated time
	format := current_time.Format("02-01-2006 3:04 PM")
	fmt.Println("Formated time:", format)

}
