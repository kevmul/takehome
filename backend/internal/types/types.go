package types

type JsonResponse struct {
	ReportingEntityName string       `json:"reporting_entity_name"`
	ReportinGentityType string       `json:"reporting_entity_type"`
	Version             string       `json:"version"`
	LastUpdatedOn       string       `json:"last_updated_on"`
	InNetwork           InNetworkDto `json:"in_network"`
}

type InNetworkDto struct {
	BillingCode            string                       `json:"billing_code"`
	BillingCodeType        string                       `json:"billing_code_type"`
	BillingCodeTypeVersion string                       `json:"billing_code_type_version"`
	Description            string                       `json:"description"`
	Name                   string                       `json:"name"`
	NegotiatedRates        []InNetworkNegotiatedRateDto `json:"negotiated_rates"`
	NegotiatedArgument     []int                        `json:"negotiated_argument"`
}

type InNetworkNegotiatedRateDto struct {
	NegotiatedPrices   []InNetworkNegotiatedRatePriceDto `json:"negotiated_prices"`
	ProviderReferences []int                             `json:"provider_references"`
}

type InNetworkNegotiatedRatePriceDto struct {
	BillingClass        string   `json:"billing_class"`
	BillingCodeModifier []string `json:"billing_code_modifier"`
	ExpirationDate      string   `json:"expiration_date"`
	NegotiatedRate      float64  `json:"negotiated_rate"`
	NegotiatedType      string   `json:"negotiated_type"`
	ServiceCode         []string `json:"service_code"`
	Setting             string   `json:"setting"`
}

type File struct {
	Description string `json:"description"`
	Location    string `json:"location"`
}

type MyData struct {
	ReportingENtityName string               `json:"reporting_entity_name"`
	ReportingENtityType string               `json:"reporting_entity_type"`
	LastUPdatedOn       string               `json:"last_updated_on"`
	Version             string               `json:"version"`
	ReportingStructure  []ReportingStructure `json:"reporting_structure"`
}

type ReportingPlan struct {
	PlanName       string `json:"plan_name"`
	PlanIdType     string `json:"plan_id_type"`
	PlanId         string `json:"plan_id"`
	PlanMarketType string `json:"plan_market_type"`
	IssuerName     string `json:"issuer_name"`
}

type ReportingStructure struct {
	ReportingPlans   []ReportingPlan `json:"reporting_plans"`
	InNetworkFiles   []File          `json:"in_network_files"`
	AllowdAmountFile File            `json:"allowed_amount_file"`
}
