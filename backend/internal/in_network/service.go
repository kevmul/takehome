package innetwork

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"take-home-challenge/internal/types"
)

var cache = &RateCache{}

//go:embed ..\/data/fidelis_index.json
var rawJSON []byte

func fetchAndBuildMap(planId string, location string) (map[string][]types.InNetworkDto, error) {
	client := &http.Client{Timeout: 0}
	resp, err := client.Get(location)
	if err != nil {
		return nil, fmt.Errorf("Could not fetch data")
	}
	defer resp.Body.Close()

	decoder := json.NewDecoder(resp.Body)

	// consume opening {
	if _, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("Malformatted json")
	}

	rates := make(map[string][]types.InNetworkDto)

	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("Failed to read key")
		}

		switch key {
		case "in_network":
			// consume opening [
			if _, err := decoder.Token(); err != nil {
				return nil, fmt.Errorf("Failed to decode entry")
			}
			for decoder.More() {
				var network types.InNetworkDto
				if err := decoder.Decode(&network); err != nil {
					return nil, fmt.Errorf("Mailfored in_network close")
				}
				rates[network.BillingCode] = append(rates[network.BillingCode], network)
			}
			// consume closing ]
			if _, err := decoder.Token(); err != nil {
				return nil, fmt.Errorf("Failed to read in_network close")
			}

		default:
			// properly skip whatever value follows this key
			if err := skipValue(decoder); err != nil {
				return nil, fmt.Errorf("Failed to skip")
			}
		}
	}

	// consume closing }
	if _, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("Malformed JSON close")
	}

	return rates, nil
}

func FindById(id string) (*types.File, error) {
	var data types.MyData
	err := json.Unmarshal(rawJSON, &data)
	if err != nil {
		log.Println("could not extract data")
		os.Exit(1)
	}

	log.Println("Searching...")

	for _, structure := range data.ReportingStructure {
		for _, plan := range structure.ReportingPlans {
			if plan.PlanId == id {
				return &structure.InNetworkFiles[0], nil
			}
		}
	}

	return nil, fmt.Errorf("id %q not found", id)
}

// skipValue fully consumes the next value (scalar, object, or array) from the decoder
func skipValue(d *json.Decoder) error {
	t, err := d.Token()
	if err != nil {
		return err
	}
	switch t {
	case json.Delim('{'), json.Delim('['):
		for d.More() {
			if err := skipValue(d); err != nil {
				return err
			}
		}
		if _, err := d.Token(); err != nil { // consume closing } or ]
			return err
		}
	}
	return nil
}
