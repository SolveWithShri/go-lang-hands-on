package main

import (
	"fmt"
	"io/ioutil"
	"math/rand"
	"strings"
)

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

// Receiver function to convert the deck to a string representation
// This function converts the deck of cards into a single string, with each card separated by a comma.
func (d deck) toString() string {
	return strings.Join([]string(d), ",")
}

// Receiver function to save the deck to a file
// This function takes a filename as an argument and writes the string representation of the deck to that file.
// It returns an error if there is an issue with writing to the file.
func (d deck) saveToFile(filename string) error {
	return ioutil.WriteFile(filename, []byte(d.toString()), 0666)
}

// Function to create a new deck from a file
// This function reads the contents of a file and converts it back into a deck of cards.
// It returns an empty deck if there is an error reading the file.
func newDeckFromFile(filename string) deck {
	bs, err := ioutil.ReadFile(filename)
	if err != nil {
		fmt.Println("Error:", err)
		return deck{}
	}

	s := strings.Split(string(bs), ",")
	return deck(s)
}

// Receiver function to shuffle the deck
// This function implements a simple shuffle algorithm that randomly swaps cards in the deck.
// It uses the rand package to generate random indices for swapping.
func (d deck) shuffle() {
	// Implementing a simple shuffle algorithm
	for i := range d {
		newPosition := rand.Intn(len(d) - 1)
		d[i], d[newPosition] = d[newPosition], d[i]
	}
}
