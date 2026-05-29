package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Card represents a single object in the Scryfall array
type Card struct {
	ID     string `json:"id"` // Note: Scryfall IDs are usually UUID strings, not int64
	Prices struct {
		Usd       string `json:"usd"`
		UsdFoil   string `json:"usd_foil"`
		UsdEtched string `json:"usd_etched"`
		Eur       string `json:"eur"`
		EurFoil   string `json:"eur_foil"`
		EurEtched string `json:"eur_etched"`
		Tix       string `json:"tix"`
	} `json:"prices"` // Crucial: matching the JSON key "prices"
}

func updatePrices() []Card {
	resp, err := http.Get("https://data.scryfall.io/oracle-cards/oracle-cards-20260528210654.json")
	if err != nil {
		fmt.Println("An http error has occurred:", err)
		return nil
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println("Error closing body:", err)
		}
	}(resp.Body)

	// Declare a slice since Scryfall data is a JSON array
	var cards []Card

	if err := json.NewDecoder(resp.Body).Decode(&cards); err != nil {
		fmt.Println("Error decoding json:", err)
		return nil
	}

	fmt.Printf("Successfully decoded %d cards\n", len(cards))
	cards = cards[:10]
	fmt.Println(cards[0])
	return cards
}
