package main

import "fmt"

func main() {
	// var name string = "rahul"
	var name = "rahul"
	// age:=20
	var age int = 20

	// var height = 5.2
    // var height float32 = 5.2
	height:=5.1

	height = 7
    
	fmt.Println(name,age,height);


	// const 

	const name1 string = "wanderda"

	// name1 = "rahul" // can't change
    
	const (
		port = "5000"
		none = "text"
		typ int = 7
	)

	fmt.Println(port ,none, typ);
}