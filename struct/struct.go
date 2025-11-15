package main

import "fmt"

// Method 1
type Person struct {
	Name string
	Age  int
	Mail string
}

// ! new struct type formula
type personal struct {
	Firstname string
	Lastname  string
	Age       int
}
type digi struct {
	Email string
	Phone int
}

type Address struct {
	House   string
	State   string
	Pincode int
}

// ! custome struct
type Emp struct {
	Person_Detail  personal
	Person_Contact digi
	Person_Address Address
}

func main() {
	// var s1 Person
	// fmt.Println("1st ", s1)

	// s1.Name = "Ved"
	// s1.Age = 25
	// s1.Mail = "vedp68986@gmail.com"
	// fmt.Println("Student 1 data:", s1)

	// Method 2 (Direct method)
	// s2 := Person{
	// 	Name: "Kayaan",
	// 	Age:  15,
	// 	Mail: "kayaan23@gmail.com",
	// }
	// fmt.Println("\nStudent 2 data:", s2)

	//new keyword
	// var s3 = Person{
	// 	Name: "Tux",
	// 	Age:  12,
	// 	Mail: "tux231@gmail.com",
	// }
	//fmt.Println("\nStudent 3 data:", s3)

	//? Custome Struct
	var emp1 Emp
	//1
	emp1.Person_Detail = personal{
		Firstname: "Tuc",
		Lastname:  "vic",
		Age:       21,
	}
	//2
	//^ In this the second method
	emp1.Person_Contact.Email = "tuxvic@gmail.com"
	emp1.Person_Contact.Phone = 132456789
	//3
	emp1.Person_Address = Address{
		House:   "Losana",
		State:   "Lss",
		Pincode: 928061,
	}
	fmt.Println(emp1)
	fmt.Println(emp1.Person_Contact.Email)
}
