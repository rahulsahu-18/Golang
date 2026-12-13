package main

import "fmt"

func main() {
	// clasic
	for i:=1; i <= 3; i++ {
		fmt.Println(i)
	}

	// range 

	for i:= range 10 {
		fmt.Println(i)
	}

	// while / go has no while loop
    i:=3
	for i <= 20 {
		fmt.Println(i)
		i = i+1
	}
}