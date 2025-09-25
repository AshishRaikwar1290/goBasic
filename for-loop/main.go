package main

import "fmt"

func main(){
	for i:=0;i<4;i++{
		fmt.Println("Number i=",i)
	}

	// for{
	// 	fmt.Println("Number i=")
	// }
   numbers := []int{1,2,3,4,5,6,7,8,9,10}
   for index, value := range numbers{
	fmt.Println("Index=", index, "Value=", value)
   }

}