package innetwork

import (
	"log"
	"sync"
	"take-home-challenge/internal/types"
)

type RateCache struct {
	mu     sync.RWMutex
	rateID string
	rates  map[string][]types.InNetworkDto // keyed by billing code
}

func (c *RateCache) Get(rateID string) (map[string][]types.InNetworkDto, error) {
	c.mu.RLock()
	if c.rateID == rateID && c.rates != nil {
		log.Printf("CACHE HIT for: %s", rateID)
		defer c.mu.RUnlock()
		return c.rates, nil
	}
	c.mu.RUnlock()
	log.Printf("CACHE MISS for: %s", rateID)

	c.mu.Lock()
	defer c.mu.Unlock()

	// Double check after acquiring write lock (race-condition)
	if c.rateID == rateID && c.rates != nil {
		return c.rates, nil
	}

	plan, err := FindById(rateID)
	if err != nil {
		return nil, err
	}

	rates, err := fetchAndBuildMap(rateID, plan.Location)
	if err != nil {
		return nil, err
	}

	c.rateID = rateID
	c.rates = rates
	return c.rates, nil
}
