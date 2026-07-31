package main

import "fmt"

func main() {

	// greet := "Hello, World!"
	// fmt.Println(greet)                 //  Hello, World!
	// fmt.Println([]byte(greet))         // [72 101 108 108 111 44 32 87 111 114 108 100 33]
	// fmt.Println(string([]byte(greet))) //Hello, World!

	cards := newDeck()

	fmt.Println("--- Printing Deck ------------------------------")
	cards.print()

	fmt.Println("--- Converting Deck to String ------------------------------")
	fmt.Println(cards.toString())

	fmt.Println("--- Saving Deck to File ------------------------------")
	cards.saveToFile("my_cards")

	fmt.Println("--- Reading Deck from File ------------------------------")
	cardsFromFile := newDeckFromFile("my_cards")
	cardsFromFile.print()

	fmt.Println("--- Shuffling Deck ------------------------------")
	cards.shuffle()
	cards.print()
}
