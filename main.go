package main

import "fmt"

func main() {

	// Way 1: Declaring a map with string keys and string values
	colors := map[string]string{
		"red":   "#ff0000",
		"green": "#00ff00",
		"blue":  "#0000ff",
	}
	fmt.Println(colors)

	// Way 2: Declaring a map with string keys and string values using var
	var colors2 map[string]string
	fmt.Println(colors2)

	// Way 3: Declaring a map with string keys and string values using make function
	colors3 := make(map[string]string)
	colors3["white"] = "#ffffff"
	colors3["black"] = "#000000"
	fmt.Println(colors3)

	// Deleting a key-value pair from a map using the delete function
	delete(colors3, "white")
	fmt.Println(colors3)

	colors4 := map[string]string{
		"red":   "#ff0000",
		"green": "#00ff00",
		"blue":  "#0000ff",
	}
	printColorsMap(colors4)
}

func printColorsMap(c map[string]string) {
	for color, hex := range c {
		fmt.Printf("%s: %s\n", color, hex)
	}
}
