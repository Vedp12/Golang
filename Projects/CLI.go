package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Student struct
type Student struct {
	ID        int
	Name      string
	Marks     []int
	Average   float64
	Grade     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Function to add a new student
func AddStudent(students *[]Student, reader *bufio.Reader) {
	fmt.Println("Enter Student ID:")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)
	ID, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("Invalid ID. Please enter a valid integer.")
		return
	}

	fmt.Println("Enter Student Name:")
	Name, _ := reader.ReadString('\n')
	Name = strings.TrimSpace(Name)

	marks := make([]int, 5)
	for i := 0; i < 5; i++ {
		fmt.Printf("Enter marks for subject %d: ", i+1)
		markStr, _ := reader.ReadString('\n')
		markStr = strings.TrimSpace(markStr)
		marks[i], err = strconv.Atoi(markStr)
		if err != nil {
			fmt.Println("Invalid marks. Please enter a valid integer.")
			return
		}
	}

	newStudent := Student{
		ID:        ID,
		Name:      Name,
		Marks:     marks,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	CalculateAverage(&newStudent)
	CalculateGrade(&newStudent)

	*students = append(*students, newStudent)

	fmt.Println("Student added successfully!")
}

// Function to calculate the average marks of a student
func CalculateAverage(student *Student) {
	sum := 0
	for _, mark := range student.Marks {
		sum += mark
	}
	student.Average = float64(sum) / float64(len(student.Marks))
}

// Function to calculate the grade of a student
func CalculateGrade(student *Student) {
	if student.Average >= 90 {
		student.Grade = "A"
	} else if student.Average >= 80 {
		student.Grade = "B"
	} else if student.Average >= 70 {
		student.Grade = "C"
	} else if student.Average >= 60 {
		student.Grade = "D"
	} else {
		student.Grade = "F"
	}
}

// Function to view a student by ID
func ViewStudent(students []Student, reader *bufio.Reader) {
	fmt.Println("Enter Student ID to view:")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)
	ID, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("Invalid ID. Please enter a valid integer.")
		return
	}

	for _, student := range students {
		if student.ID == ID {
			PrintStudentReport(student)
			return
		}
	}

	fmt.Println("Student not found.")
}

// Function to update student marks
func UpdateMarks(students []Student, reader *bufio.Reader) {
	fmt.Println("Enter Student ID to update marks:")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)
	ID, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("Invalid ID. Please enter a valid integer.")
		return
	}

	for i, student := range students {
		if student.ID == ID {
			for j := 0; j < 5; j++ {
				fmt.Printf("Enter new marks for subject %d: ", j+1)
				markStr, _ := reader.ReadString('\n')
				markStr = strings.TrimSpace(markStr)
				students[i].Marks[j], err = strconv.Atoi(markStr)
				if err != nil {
					fmt.Println("Invalid marks. Please enter a valid integer.")
					return
				}
			}
			students[i].UpdatedAt = time.Now()
			CalculateAverage(&students[i])
			CalculateGrade(&students[i])
			fmt.Println("Marks updated successfully!")
			return
		}
	}

	fmt.Println("Student not found.")
}

// Function to show all students
func ShowAllStudents(students []Student) {
	if len(students) == 0 {
		fmt.Println("No students to show.")
		return
	}

	for _, student := range students {
		PrintStudentReport(student)
		fmt.Println("--------------------")
	}
}

// Function to print student report
func PrintStudentReport(student Student) {
	fmt.Println("Student ID:", student.ID)
	fmt.Println("Name:", student.Name)
	fmt.Println("Marks:", student.Marks)
	fmt.Println("Average:", student.Average)
	fmt.Println("Grade:", student.Grade)
	fmt.Println("Created At:", student.CreatedAt.Format(time.RFC1123))
	fmt.Println("Last Updated:", student.UpdatedAt.Format(time.RFC1123))
}

func main() {
	students := []Student{}
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nStudent Management System")
		fmt.Println("1. Add Student")
		fmt.Println("2. View Student by ID")
		fmt.Println("3. Update Marks")
		fmt.Println("4. Show All Students")
		fmt.Println("5. Exit")

		fmt.Print("Enter your choice: ")
		choiceStr, _ := reader.ReadString('\n')
		choiceStr = strings.TrimSpace(choiceStr)
		choice, _ := strconv.Atoi(choiceStr)

		switch choice {
		case 1:
			AddStudent(&students, reader)
		case 2:
			ViewStudent(students, reader)
		case 3:
			UpdateMarks(students, reader)
		case 4:
			ShowAllStudents(students)
		case 5:
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}
}
