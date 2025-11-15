//Pratice 2

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type student struct {
	Seno    int
	Sname   string
	Marks   []int
	Average float64
	Grade   string
}

func main() {
	//^ Add student
	//! eno
	fmt.Println("Enter e-no:")
	Seno_str, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	Seno_str = strings.TrimSpace(Seno_str) //* Remove leading/trailing spaces
	Seno, _ := strconv.Atoi(Seno_str)
	//! Name
	fmt.Println("Enter Name:")
	Sname, _ := bufio.NewReader(os.Stdin).ReadString('\n')

	//! Marks : add multiple
	marks := make([]int, 5)
	subs := []string{"maths", "ss", "sci", "phy", "che"}
	for i := 0; i < 5; i++ {
		fmt.Println("Marks in ", subs[i])
		marksStr, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		marksStr = strings.TrimSpace(marksStr)
		marks[i], _ = strconv.Atoi(marksStr)
	}
	newStudent := student{
		Seno:  Seno,
		Sname: Sname,
		Marks: marks,
	}
	//^ Calculate Average
	CalculateAverage(&newStudent)
	CalculateGrade(&newStudent)

	fmt.Println("Student added ")
	fmt.Println("e-no:", newStudent.Seno)
	fmt.Println("Name:", newStudent.Sname)

	for i := 0; i < 5; i++ {
		fmt.Printf("%s : %d, ", subs[i], marks[i])
	}
	fmt.Println("\nAverage:", newStudent.Average)
	fmt.Println("Grade:", newStudent.Grade)
	// fmt.Println("Average calculated")

}

func CalculateAverage(s *student) {
	sum := 0
	for _, mark := range s.Marks {
		sum += mark
	}
	s.Average = float64(sum) / float64(len(s.Marks))
}
func CalculateGrade(s *student) {
	// sa := student.Average
	if s.Average >= 90 {
		s.Grade = "A"
	} else if s.Average >= 80 {
		s.Grade = "B"
	} else if s.Average >= 70 {
		s.Grade = "C"
	} else if s.Average >= 60 {
		s.Grade = "D"
	} else {
		s.Grade = "F"
	}
}
