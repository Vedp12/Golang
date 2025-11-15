package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

type Todo struct {
	UserID    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// * GET Method
func Get_() {
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		fmt.Println("Error while requesting:", err)
		return
	}
	defer res.Body.Close()

	fmt.Println("Decoding the response...")
	var todo Todo
	if err := json.NewDecoder(res.Body).Decode(&todo); err != nil {
		fmt.Println("Error while decoding:", err)
		return
	}

	fmt.Println(todo)
}

// * POST Method
func POST_() {

	todo := Todo{
		UserID:    25,
		Title:     "Go lang",
		Completed: true,
	}

	jsonData, err2 := json.Marshal(todo)
	if err2 != nil {
		fmt.Println("Error while marshalling:", err2)
		return
	}

	jsonReader := strings.NewReader(string(jsonData))

	url := "https://jsonplaceholder.typicode.com/todos"

	res, err3 := http.Post(url, "application/json", jsonReader)
	if err3 != nil {
		fmt.Println("Error while posting:", err3)
		return
	}
	defer res.Body.Close()
	ResStr_Read, _ := ioutil.ReadAll(res.Body)
	fmt.Println("POST Response: ", string(ResStr_Read))
}

// * Update Method
func UPDATE_() {
	todo := Todo{
		UserID:    5,
		Title:     "Ved patel",
		Completed: true,
	}
	jsonUPData, err2 := json.Marshal(todo)
	if err2 != nil {
		fmt.Println("Error while marshalling:", err2)
		return
	}
	jsonReader := strings.NewReader(string(jsonUPData))
	urls := "https://jsonplaceholder.typicode.com/todos/1"
	reqs, err := http.NewRequest(http.MethodPut, urls, jsonReader)
	if err != nil {
		fmt.Println("Error while Puting:", err)
		return
	}
	reqs.Header.Set("Content-type", "application/json")
	client := http.Client{}
	res, _ := client.Do(reqs)

	defer res.Body.Close()
	ResStr_Readu, _ := ioutil.ReadAll(res.Body)
	fmt.Println("Update Response: ", string(ResStr_Readu))
}
func DELETE_() {
	urls := "https://jsonplaceholder.typicode.com/todos/1"
	reqs, err := http.NewRequest(http.MethodDelete, urls, nil)
	if err != nil {
		fmt.Println("Error while DELETE:", err)
		return
	}
	client := http.Client{}
	res, _ := client.Do(reqs)

	defer res.Body.Close()
	// ResStr_Readu, _ := ioutil.ReadAll(res.Body)
	fmt.Println("Delete Response: ", res.Status)
}

// * Main
func main() {
	Get_()
	POST_()
	UPDATE_()
	DELETE_()
}
