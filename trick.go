package main

// import "fmt"

// ---------------------------------------------------------------------------------
// Trick 1
// func main() {
// 	fmt.Println("Trick 1")

// 	greeting := "Hi There!"
// 	go (func() {
// 		fmt.Println("2 -> ", greeting)

// 	})()
// }

// ---------------------------------------------------------------------------------
// Trick 2
// func main() {
// 	fmt.Println("Trick 2")
// 	c := make(chan string)
// 	c <- []byte("Hi there!")
// }

// ---------------------------------------------------------------------------------
// Trick 2
// func main() {
// 	fmt.Println("Trick 3")
// 	c := make(chan string)
// 	c <- "Hi there!"
// }
