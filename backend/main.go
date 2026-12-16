package main

import (
	"log"
	"time"
)

func main() {
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		log.Fatalf("failed to load timezone: %v", err)
	}

	time.Local = loc
}
