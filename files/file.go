package main

import (
	"fmt"
	"io"
	// "io/ioutil"
	"os"
)

func main() {
	//? create a file

	file, err := os.Create("ex1.txt")
	if err != nil {
		fmt.Println("Error while creating a file", err)
	} else {
		fmt.Println("file created successfully")
	}
	defer file.Close()

	file_content := "Hello world"

	Byte, _ := io.WriteString(file, file_content)
	fmt.Println("byte it carry:", Byte)

	//? Open and read a file
	// ! M1
	file1, _ := os.Open("ex1.txt")
	defer file1.Close()

	buffer := make([]byte, 1024)
	for {
		n, err := file1.Read(buffer)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("Error while opening the file", err)
			return
		}
		fmt.Println(string(buffer[:n]))
	}
	// ! M2
	content, err := os.ReadFile("ex1.txt")
	if err != nil {
		fmt.Println("Error while opening the file", err)
		return
	}
	fmt.Println(string(content))
}
