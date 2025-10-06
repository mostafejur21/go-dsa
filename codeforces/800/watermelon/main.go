package main

import (
	"fmt"
)


func main() {
	// https://codeforces.com/problemset/problem/4/A
	var input int
	fmt.Scan(&input)
	if input > 2 && input % 2 == 0 {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}
}