package main

import "fmt"

func main(){
	var n, k int
	_, err := fmt.Scan(&n, &k)
	if err != nil {
		fmt.Println("Error reading n and k:", err)
	}
	scores := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&scores[i])
	}

	res := 0

	for i := 0; i < n; i++ {
		if scores[i] > 0 && scores[i] >= scores[k-1] {
			res++
		}
	}
	fmt.Println(res)
}
