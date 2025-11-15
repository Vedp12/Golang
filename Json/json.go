package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	IsMale bool   `json:"Ismale"`
}

func main() {
	person1 := Person{Name: "ved", Age: 20, IsMale: true}
	// fmt.Println(person1)

	//* Converting Struct into Json data (Marshalling)

	jsondata, _ := json.Marshal(person1)
	fmt.Println("Marshalling: ", string(jsondata))

	//* Converting Json into Struct (UnMarshalling)

	var Dperson Person
	err := json.Unmarshal([]byte(jsondata), &Dperson)
	if err != nil {
		fmt.Println("Error while Unmarshalling", err)
	} else {
		fmt.Println("UnMarshalling: ", Dperson)

	}
}
