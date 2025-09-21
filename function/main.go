package main

import (
	"fmt"
)

func simpleFunction(){
	fmt.Println("Hello, playground")
}
func add(a,b int) (res int) {
	res = a + b
	return
}

func main() {
	fmt.Println(add(1,2))
	simpleFunction()
}