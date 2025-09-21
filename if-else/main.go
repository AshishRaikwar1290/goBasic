package main

import "fmt"

func main() {
	x := 21
	if x > 5 {
		fmt.Println("Hey")
	} else if x > 10 {
		fmt.Println("Hi")
	} else {
		fmt.Println("Hello")
	}
}
