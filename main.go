package main

import "fmt"

func main() {
	p1 := person{firstName: "Shrikant", lastName: "Adhav"}
	fmt.Printf("Name [With field names]: %s %s\n", p1.firstName, p1.lastName)
	// Name [With field names]: Shrikant Adhav

	p2 := person{"John", "Doe"}
	fmt.Printf("Name [With order defined in struct]: %s %s\n", p2.firstName, p2.lastName)
	// Name [With order defined in struct]: John Doe

	var p3 person
	fmt.Println("Name [With default values]:", p3)
	// Name [With default values]: { }
	fmt.Printf("Name [With default values]: %+v\n", p3)
	// Name [With default values]: {firstName: lastName:}

	p4 := person{firstName: "Jane"}
	fmt.Printf("Name [With only first name]: %+v\n", p4)
	// Name [With only first name]: {firstName:Jane lastName:}

	var p5 person
	p5.firstName = "Alice"
	p5.lastName = "Smith"
	fmt.Printf("Name [With default values]: %+v\n", p5)
	// Name [With default values]: {firstName:Alice lastName:Smith}
}
