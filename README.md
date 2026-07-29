# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

## Practice Go lang concepts

Go Playground at https://go.dev/play/


# Section 3

### Variable declaration

```
var card string = "Ace of spades"
```

```
card := "Ace of spades"
```

```
var deckSize int
deckSize = 52
```


### Variable - 
1. Static type
2. Fundamental Types
    - bool
    - string
    - int
    - float64
    - and more ...
3. := 
    - Define new variable,
    - Assign value to it, 
    - type will be inferred based on value assigned.



### Function declaration - 

```
func newCard() string {
	return "Five of Diamonds"
}
```


### Function - 
1. Return type
2. If 2 files are part of same package - we can call function defined in 1 from other withot importing that file.