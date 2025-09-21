package main

import "fmt"

func main(){
	// numbers := []int{1,2,3,4,5}
	// numbers = append(numbers, 6,7,8,9,10)
	// fmt.Println(numbers)

	numbers:= make([]int, 3, 5)
	numbers = append(numbers, 1,2,4,5)
	fmt.Println(numbers)
	fmt.Println(len(numbers))
	fmt.Println(cap(numbers))
}