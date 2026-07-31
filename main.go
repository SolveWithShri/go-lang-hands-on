package main

import "fmt"

func main() {
	p1 := person{
		firstName: "Shrikant",
		lastName:  "Adhav",
		contact: contactInfo{
			email:   "shrikantadhav11@gmail.com",
			zipCode: 412207,
		},
	}
	fmt.Printf("Name [With default values]: %+v\n", p1)
	// Name [With default values]: {firstName:Shrikant lastName:Adhav contact:{email:shrikantadhav11@gmail.com zipCode:412207}}

	p1.print()
	// Name: Shrikant Adhav
	// Contact: shrikantadhav11@gmail.com, 412207

	p2 := person{
		firstName: "Shrikant",
		lastName:  "Adhav",
		contact: contactInfo{
			email:   "shrikantadhav11@gmail.com",
			zipCode: 412207,
		},
	}
	p2.updateFirstName("Shrikant Updated")
	p2.print()
	// Name: Shrikant Updated
	// Contact: , 0

	var p3 person
	// pointer to person struct - You can turn a struct into a pointer by using the & operator
	pointerToPerson := &p3
	pointerToPerson.updateFirstNamePointer("Shrikant Updated with pointer receiver")
	pointerToPerson.print()
	// Name: Shrikant Updated with pointer receiver
	// Contact: , 0
}
