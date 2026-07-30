package main

import "fmt"

type deck []string

// Function to create a new deck of cards
func newDeck() deck {
	cards := deck{}

	cardSuites := []string{"Spades", "Diamonds", "Hearts", "Clubs"}
	cardValues := []string{"Ace", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Jack", "Queen", "King"}

	for _, suit := range cardSuites {
		for _, value := range cardValues {
			cards = append(cards, fmt.Sprintf("%s of %s", value, suit))
		}
	}

	return cards
}

// Receiver function to print the cards in the deck
func (d deck) print() {
	for i, card := range d {
		fmt.Printf("Card at index %d: %s\n", i, card)
	}
}

// Function to deal a hand of cards from the deck
func deal(d deck, handSize int) (deck, deck) {
	return d[:handSize], d[handSize:]
}
