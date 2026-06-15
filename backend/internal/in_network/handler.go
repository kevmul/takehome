package innetwork

import (
	"log"
	"net/http"
	"strconv"
	"take-home-challenge/internal/pagination"
	"take-home-challenge/internal/types"

	"github.com/gin-gonic/gin"
)

type handler struct{}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) ListNetwork(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 500 {
		limit = 50
	}

	planId := c.Params.ByName("plan-id")

	ratesMap, err := cache.Get(planId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plan not found"})
		return
	}

	// flatten map values into a slice
	plans := make([][]types.InNetworkDto, 0, len(ratesMap))

	for _, v := range ratesMap {
		plans = append(plans, v)
	}
	rates := pagination.Paginate(plans, page, limit)

	c.JSON(http.StatusOK, rates)
}

func (h *handler) SearchNetwork(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 500 {
		limit = 50
	}

	planId := c.Params.ByName("plan-id")
	var body struct {
		BillingCode string `json:"billingCode"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.BillingCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "billing_code is required"})
		return
	}
	log.Printf("BILLING CODE: %s", body.BillingCode)

	rates, err := cache.Get(planId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plan not found"})
		return
	}

	result, ok := rates[body.BillingCode]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Billing code not found"})
		return
	}

	r := pagination.Paginate(result, page, limit)

	c.JSON(http.StatusOK, r)
}
