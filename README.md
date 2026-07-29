# go-lang-hands-on

## Udemy
- https://www.udemy.com/course/go-the-complete-developers-guide/
- https://github.com/StephenGrider/GoCasts/tree/master/diagrams

## Practice Go lang concepts

Go Playground at https://go.dev/play/


# Section 3

### Array

```
cards := [2]string{"Ace of Diamonds", "Five of Diamonds"}
```


### Array - 
1. Fixed size
2. Data type assigned is must



### Slice - 

```
cards := []string{"Ace of Diamonds", ""}
```


### Slice - 
1. Size can grow or shrink
2. Data type assigned is must



### For loop - 

```
for index, card := range cards {
    fmt.Printf("Card at index %d: %s\n", i, card)
}
```


### For loop - 
1. := - every time new variable will be initialised.


