package main

import "fmt"

type bot interface {
	getGreeting(string) string
}

func printGreeting(b bot, name string) {
	fmt.Println(b.getGreeting(name))
}

type englishBot struct{}

func (englishBot) getGreeting(name string) string {
	return "Hi, " + name
}

type spanishBot struct{}

func (spanishBot) getGreeting(name string) string {
	return "Hola, " + name
}

func main() {
	english := englishBot{}
	spanish := spanishBot{}

	// Directly calling the getGreeting method on the structs
	fmt.Println("*** Directly calling the getGreeting method on the structs: ***")
	fmt.Println(english.getGreeting("Shrikant"))
	fmt.Println(spanish.getGreeting("Shrikant"))

	// Using interface to call the getGreeting method
	fmt.Println("*** Using interface to print greeting: ***")
	printGreeting(english, "Shrikant")
	printGreeting(spanish, "Shrikant")
}
