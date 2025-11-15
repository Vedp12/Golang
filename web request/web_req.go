package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	fmt.Println("Web request")
	res, err := http.Get("https://api.monkeytype.com/leaderboards/xp/weekly")
	if err != nil {
		fmt.Println("Getting error while using Get", err)
		return
	}
	defer res.Body.Close()
	fmt.Printf("Type of res is %T \n\n", res)
	data, _ := ioutil.ReadAll(res.Body)
	// fmt.Println(data)
	fmt.Println("Response", string(data))
}
