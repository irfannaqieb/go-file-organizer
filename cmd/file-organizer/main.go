package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/irfannaqieb/go-file-organizer/internal/organizer"
)

func main() {
	sourceDir := flag.String("source", ".", "The source directory to organize")
	flag.Parse()

	if err := organizer.Organize(*sourceDir); err != nil {
		log.Fatalf("Error organizing files: %v", err)
	}

	fmt.Println("Files organized successfully.")
}