package llm

type BudgetLevel string

const (
	BudgetNormal BudgetLevel = "normal"
	BudgetLow    BudgetLevel = "low"
	BudgetNone   BudgetLevel = "none"
)

func (r *ModelRequest) SetBudget(level BudgetLevel) {
	if r.Metadata == nil {
		r.Metadata = make(map[string]string)
	}
	r.Metadata["budget"] = string(level)
}

func (r *ModelRequest) GetBudget() BudgetLevel {
	if r.Metadata == nil {
		return BudgetNormal
	}
	if v, ok := r.Metadata["budget"]; ok {
		return BudgetLevel(v)
	}
	return BudgetNormal
}
