package main

import "fmt"

func main() {
	cards := []string{"Ace of Spades", newCard()}
	fmt.Printf("Cards: %s\n", cards)
	fmt.Printf("Card at 0th: %s\n", cards[0])
	fmt.Printf("Card at 1st: %s\n", cards[1])

	cards = append(cards, "Six of Hearts")
	fmt.Printf("Cards after appending: %s\n", cards)

	for i, card := range cards {
		fmt.Printf("Card at index %d: %s\n", i, card)
	}
}

func newCard() string {
	return "Five of Diamonds"
}
