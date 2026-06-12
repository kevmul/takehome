package fidelis

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type handler struct{}

func NewHandler() *handler {
	return &handler{}
}

//go:embed ..\/data/fidelis_index.json
var rawJSON []byte

type MyData struct {
	ReportingENtityName string `json:"reporting_entity_name"`
	ReportingENtityType string `json:"reporting_entity_type"`
	LastUPdatedOn       string `json:"last_updated_on"`
	Version             string `json:"version"`
}

func LoadData() (MyData, error) {
	var data MyData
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
