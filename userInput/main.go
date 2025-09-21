package main

import (
	"fmt"
	"bufio"
	"os"
)

func main() {
	// Example with fmt.Scanln()
	// var name string
	// fmt.Scanln(&name)
	// fmt.Println("Hello", name)

	// Example with bufio.NewReader
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n') 
	fmt.Println(name)                   
}
