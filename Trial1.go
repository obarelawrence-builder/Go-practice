package main

import (
	"fmt"
	"time"
)

// Record represents a simple data structure to test nesting and indentation
type Record struct {
	ID        int
	Payload   string
	IsActive  bool
	Timestamp time.Time
}

func main() {
	fmt.Println("--- Gitea Integration Test ---")

	// Creating a slice of records to verify multi-line formatting
	data := []Record{
		{
			ID:        101,
			Payload:   "Initialization successful",
			IsActive:  true,
			Timestamp: time.Now(),
		},
		{
			ID:        102,
			Payload:   "Testing mobile paste spacing",
			IsActive:  false,
			Timestamp: time.Now(),
		},
	}

	for _, entry := range data {
		status := "INACTIVE"
		if entry.IsActive {
			status = "ACTIVE"
		}

		// Testing formatted string alignment
		fmt.Printf("[%s] ID: %d | Message: %s\n", status, entry.ID, entry.Payload)
	}

	fmt.Println("------------------------------")
	fmt.Printf("Test executed at: %s\n", time.Now().Format("15:04:05"))
}
