package fidelis

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"take-home-challenge/internal/types"

	"github.com/gin-gonic/gin"
)

type handler struct{}

func NewHandler() *handler {
	return &handler{}
}

//go:embed ..\/data/fidelis_index.json
var rawJSON []byte

func LoadData() (types.MyData, error) {
	var data types.MyData
	err := json.Unmarshal(rawJSON, &data)
	return data, err
}

func (h *handler) ListPlans(c *gin.Context) {
	var body map[string]any
	err := json.Unmarshal(rawJSON, &body)
	if err != nil {
		log.Println("could not extract data")
		os.Exit(1)
	}

	c.JSON(http.StatusOK, gin.H{"data": body})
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
