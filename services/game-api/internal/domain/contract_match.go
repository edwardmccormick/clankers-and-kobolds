package domain

type ContractMatch struct {
	ContractID string  `json:"contractId"`
	Confidence float64 `json:"confidence"`
	Reason     string  `json:"reason"`
}

type ContractDeviation struct {
	ContractID     string `json:"contractId"`
	Original       string `json:"original"`
	ProposedChange string `json:"proposedChange"`
	Reason         string `json:"reason"`
	RequiresConsent bool  `json:"requiresConsent"`
}
