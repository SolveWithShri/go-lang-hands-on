package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	links := []string{
		"https://www.amazon.com",
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.twitter.com",
		"https://www.linkedin.com",
		"https://www.github.com",
		"https://www.stackoverflow.com",
	}

	channel := make(chan string)

	for index, link := range links {
		fmt.Printf("%d. Checking link: %s\n", index, link)
		go checkLink(link, channel)
	}

	// We got only one result from the channel,
	// but we have three links to check.
	// So we need to loop through the channel to get all the results.
	// fmt.Println("Result:", <-channel)

	// We can use a for loop to get all the results from the channel.
	// We can use the length of the links slice to determine how many results we need to get from the channel.
	// for i := 0; i < len(links); i++ {
	// 	fmt.Println("Result:", <-channel)
	// }

	// We can also use an infinite loop to get all the results from the channel.
	// for {
	// 	fmt.Println("Result:", <-channel)
	// }

	// We can also use a range loop to get all the results from the channel.
	// for link := range channel {
	// 	go checkLink(link, channel)
	// }

	// We can also use a range loop to get all the results from the channel.
	// time sleep is used to wait for a few seconds before checking the link again.
	// for link := range channel {
	// 	go checkLink(link, channel)
	// }

	// We can also use a range loop to get all the results from the channel.
	for l := range channel {
		go func(link string) {
			time.Sleep(5 * time.Second)
			checkLink(link, channel)
		}(l)
	}
}

func checkLink(link string, channel chan string) {
	fmt.Println("Started checking link:", link)

	// Simulate checking the link (e.g., making an HTTP request)
	// For demonstration purposes, we'll just send the link back to the channel
	_, err := http.Get(link)
	if err != nil {
		fmt.Println(link, "might be down!")
		channel <- link
		return
	}

	fmt.Println(link, "is up!")
	channel <- link
}
