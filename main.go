package main

import (
	"fmt"
	"log"
)

func main() {
	// Load config -> Config.go
	config, err := NewConfig()
	if err != nil {
		log.Fatalln(err)
	}

	// API call
	apod, err := fetchAPOD(config.UrlApod)
	if err != nil {
		log.Fatalln(err)
	}

	// Print data
	fmt.Println("Title: " + apod.Title)
	fmt.Println("Date: " + apod.Date)
	fmt.Println("Caption: " + apod.Explanation)
}
