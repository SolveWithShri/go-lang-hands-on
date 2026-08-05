package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
)

type logWriter struct{}

func (logWriter) Write(bs []byte) (n int, err error) {
	fmt.Print(string(bs))
	return len(bs), nil
}

func main() {

	// Fetch data from a URL
	resp, err := http.Get("https://www.google.com")
	if err != nil {
		fmt.Println("Error fetching data:", err)
		return
	}
	fmt.Println("Response Status:", resp.Status)

	// Read the response body
	bs := make([]byte, 99999)
	resp.Body.Read(bs)

	// Print the response body as a string
	fmt.Println(string(bs))

	// Write the response body to a file
	ioutil.WriteFile("google_html", bs, 0666)

	// Copy the response body to stdout
	io.Copy(os.Stdout, resp.Body)

	// Copy the response body to a custom log writer
	lw := logWriter{}
	io.Copy(lw, resp.Body)
}
