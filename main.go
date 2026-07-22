package main

import "fmt"

func main() {

	var card string = "Ace of spades"
	// card := "Ace of spades"
	fmt.Println(card)
	fmt.Printf("Card: %s\n", card)

	var deckSize int
	deckSize = 52
	fmt.Printf("Deck Size: %d\n", deckSize)

	newCard := newCard()
	fmt.Printf("New Card: %s\n", newCard)
}

func newCard() string {
	return "Five of Diamonds"
}
