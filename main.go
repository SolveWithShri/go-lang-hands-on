package main

import "fmt"

func main() {
	cards := deck{"Ace of Spades", newCard()}
	fmt.Printf("Cards: %s\n", cards)
	fmt.Printf("Card at 0th: %s\n", cards[0])
	fmt.Printf("Card at 1st: %s\n", cards[1])

	cards = append(cards, "Six of Hearts")
	fmt.Printf("Cards after appending: %s\n", cards)

	for i, card := range cards {
		fmt.Printf("Card at index %d: %s\n", i, card)
	}

	fmt.Printf("--- Printing Cards ------------------------------\n")

	cards.print()

	fmt.Printf("--- New Deck ------------------------------\n")

	cards2 := newDeck()
	cards2.print()

	fmt.Printf("--- Dealing a Hand ------------------------------\n")

	hand, remainingDeck := deal(cards2, 5)
	hand.print()
	remainingDeck.print()
}

func newCard() string {
	return "Five of Diamonds"
}
