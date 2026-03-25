package main

import (
	"fmt"
	"log"
	"net/http"
	"paytabs-assessment/internal/handlers"
	"paytabs-assessment/internal/models"
	"paytabs-assessment/internal/store"
	"paytabs-assessment/internal/utils"
)

func main() {
	// Initialize Store
	s := store.NewInMemoryStore()

	// Seed some initial data
	s.SeedCard(&models.Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PINHash:    utils.HashPIN("1234"),
		Balance:    1000.0,
		Status:     models.StatusActive,
	})

	s.SeedCard(&models.Card{
		CardNumber: "1234567890123456",
		CardHolder: "Jane Smith",
		PINHash:    utils.HashPIN("5678"),
		Balance:    500.0,
		Status:     models.StatusActive,
	})

	s.SeedCard(&models.Card{
		CardNumber: "9999888877776666",
		CardHolder: "Blocked User",
		PINHash:    utils.HashPIN("0000"),
		Balance:    100.0,
		Status:     models.StatusBlocked,
	})

	// Initialize Handlers
	h := handlers.NewHandler(s)

	// Set up Routes
	http.HandleFunc("/api/transaction", h.TransactionHandler)
	http.HandleFunc("/api/card/balance/", h.BalanceHandler)
	http.HandleFunc("/api/card/transactions/", h.HistoryHandler)

	// Start Server
	port := ":8080"
	fmt.Printf("Transaction Processing Engine starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
