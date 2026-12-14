package main

import "fmt"

func main() {
	// const age int = 18

	const age int = 18;if age >= 18{
	fmt.Println("user is adult",age)
	}else{
	fmt.Println("user is teenager",age)
	}

	const (
		admin string = "noAllow"
		isAllowed bool = false
	)

	if admin == "allow" || isAllowed == true {
		fmt.Println("you areallowed")
	}else if isAllowed == false {
		fmt.Println("you not allowed")
	}

	// switch 

	var day = 8;

	switch day {
	case 1:
		fmt.Println("sunday")
	case 2:
		fmt.Println("monday")
	case 3:
		fmt.Println("tuesday")
	case 4:
		fmt.Println("wednessday")	
	case 5:
		fmt.Println("thurseday")
	case 6:
		fmt.Println("saturday")
		
	default:
		fmt.Println("Regular weekday")
	}
   
}