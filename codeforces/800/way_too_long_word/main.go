package main

import (
	"fmt"
	"strconv"
)

func wayToLongWord (s string) string {
	var result string
	if len(s) > 10 {
		result = string(s[0]) + strconv.Itoa(len(s) - 2) + string(s[len(s)-1])
		} else {
			result = s
	}
	return result
}

func main(){
	// https://codeforces.com/problemset/problem/71/A
	var n int
	fmt.Scan(&n)
	for i:= 0; i < n; i++ {
		var s string
		fmt.Scan(&s)
		fmt.Println(wayToLongWord(s))
	}
}
