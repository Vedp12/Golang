package main

import (
	"fmt"
	"net/url"
)

func main() {
	fmt.Println("URLs")
	urls := "http://example.com/hel?ved=value1&key2=value2"
	parseURL, _ := url.Parse(urls)
	fmt.Println(parseURL)
	fmt.Println("\nScheme :", parseURL.Scheme)
	fmt.Println("Host :", parseURL.Host)
	fmt.Println("Path :", parseURL.Path)
	fmt.Println("RawQuery :", parseURL.RawQuery)
	fmt.Printf("Type of url: %T\n", parseURL)

	//? we can also change the path
	parseURL.Path = "/student"
	parseURL.RawQuery = "username=ved"
	fmt.Println(parseURL)
}
