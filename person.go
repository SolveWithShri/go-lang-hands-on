package main

import "fmt"

type person struct {
	firstName string
	lastName  string
	contact   contactInfo
}

type contactInfo struct {
	email   string
	zipCode int
}

// Another way to define a struct with embedded struct
// type personWithContactInfo struct {
// 	firstName string
// 	lastName  string
// 	contactInfo // Name of the struct is used as a field name
// }

//  Struct with receiver function
func (p person) print() {
	fmt.Printf("Name: %s %s\n", p.firstName, p.lastName)
	fmt.Printf("Contact: %s, %d\n", p.contact.email, p.contact.zipCode)
}

// Struct with pointer receiver function
func (p *person) updateFirstName(newFirstName string) {
	(*p).firstName = newFirstName
}

// Struct with pointer receiver function using pointer dereferencing
// *person -> pointer to person struct
// (*pointerToPerson).firstName -> dereferencing the pointer to access the firstName field
func (pointerToPerson *person) updateFirstNamePointer(newFirstName string) {
	// You can turn a pointer into a struct by using the * operator
	(*pointerToPerson).firstName = newFirstName
}
