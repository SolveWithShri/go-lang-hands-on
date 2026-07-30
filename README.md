# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

# Practice Go lang concepts

1. Go is not an Object-oriented programming language 

2. So no concept of classes in Go

3. New type defined

```
type deck []string
```

4. Receiver Function

```
func (cards deck) print() {
	for i, card := range cards {
		fmt.Printf("Card at index %d: %s\n", i, card)
	}
}
```

- cards - instance of deck
- deck - type
- This is similar to word `this` or `self` in javascript

5. Variable declared with `_` 
    - If we dont want use specific variable 
    - declare with `_`


6. Slices -
     - Starts with `0` index
     - To access item at specific index 
        -> `cards[0]`, `cards[3]` and go on
     - To access item at specific range 
        -> slice[StartIndexIncluding:upToNotIncluding]
        -> `cards[0:2]` -> get items from index 0 to 1
        -> `cards[:2]` -> get items from index 0 to 1 -> StartIndexIncluding is excluded from syntax
        -> `cards[2:]` -> get items from index 2 to end of slice -> upToNotIncluding is excluded from syntax


7. Function parameter and return types

```
func deal(d deck, handSize int) (deck, deck) {
	return d[:handSize], d[handSize:]
}
```