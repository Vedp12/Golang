//Method 1: Scan

//package main
//
//import (
//	"bufio" "fmt"	"os"
//)
//
//func main() {
//	var name string
//	fmt.Scan(&name)
//	fmt.Println("Hello, ", name)
//}

// Method 2: bufio (Proper method)
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin) // Stdinput Standard input
	name, _ := reader.ReadString('\n')
	fmt.Println("Hello, ", name)
 
}
