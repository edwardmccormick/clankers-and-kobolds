package domain

type TurnComplexity string

const (
	ComplexityTrivial     TurnComplexity = "trivial"
	ComplexitySimple      TurnComplexity = "simple"
	ComplexityAdjudicated TurnComplexity = "adjudicated"
	ComplexityComplex     TurnComplexity = "complex"
	ComplexityExpansion   TurnComplexity = "expansion"
)

type CostClass string

const (
	CostFreeish       CostClass = "freeish"
	CostCheap         CostClass = "cheap"
	CostNormal        CostClass = "normal"
	CostExpensive     CostClass = "expensive"
	CostVeryExpensive CostClass = "very_expensive"
)

type CostEstimate struct {
	CostClass     CostClass `json:"costClass"`
	Reason        string    `json:"reason"`
	ExpectedCalls int       `json:"expectedCalls"`
	MaxBudgetUSD  float64   `json:"maxBudgetUsd"`
}

var ComplexityToCostClass = map[TurnComplexity]CostClass{
	ComplexityTrivial:     CostFreeish,
	ComplexitySimple:      CostCheap,
	ComplexityAdjudicated: CostNormal,
	ComplexityComplex:     CostExpensive,
	ComplexityExpansion:   CostVeryExpensive,
}

var ComplexityBudgets = map[TurnComplexity]float64{
	ComplexityTrivial:     0.0001,
	ComplexitySimple:      0.0005,
	ComplexityAdjudicated: 0.002,
	ComplexityComplex:     0.005,
	ComplexityExpansion:   0.02,
}
