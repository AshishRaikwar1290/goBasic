package main

import (
	"fmt")

func divide(a, b float64) (float64, error) {
	if(b == 0){
		return a, fmt.Errorf("Division by zero")
	}
	return a/b, nil
}

func main (){
	ans, _ := divide(10,0)
	fmt.Println(ans)
}