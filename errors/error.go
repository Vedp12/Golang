package main

import "fmt"

func Errorfuc(a, b float32) (float64, string) {
	if b == 0 {
		return 0, " Cannot divide by zero"
	} else {
		return 0, "nil"
	}
}
func main() {
	fmt.Println("Error handling")
	ans, _ := Errorfuc(3, 0)
	fmt.Println(ans)
}
