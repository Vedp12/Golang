package main

import (
	"fmt"
	"strings"
)

func main() {
	//^ Splitting
	str := "app,soft,web"
	parts := strings.Split(str, ",")
	fmt.Println(parts)

	//^Counting
	cstr := "121341545111"
	count := strings.Count(cstr, "1")
	fmt.Println(count)

	//^Trim
	tstr := "    abc    "
	trim := strings.TrimSpace(tstr)
	fmt.Println(trim)

	//^Append
	astr1 := "Ved"
	astr2 := "Patel"
	appen := strings.Join([]string{astr1, astr2}, " ")
	fmt.Println(appen)
}
