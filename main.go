package main

import "fmt"

func main() {
	links := []string{
		"https://facebook.com",
		"https://golang.org",
		"https://github.com",
	}

	for _, link := range links {
		fmt.Println(link)
	}
}
