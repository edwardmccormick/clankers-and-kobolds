package domain

type BoundaryStatus string

const (
	BoundaryKnown      BoundaryStatus = "known"
	BoundaryExpandable BoundaryStatus = "expandable"
	BoundaryBlocked    BoundaryStatus = "blocked"
)

type BoundaryCheck struct {
	Status BoundaryStatus `json:"status"`
	Reason string         `json:"reason"`
}

type BlockReason string

const (
	BlockGenreViolation    BlockReason = "genre_violation"
	BlockPhysicsViolation  BlockReason = "physics_violation"
	BlockSafetyViolation   BlockReason = "safety_violation"
	BlockCanonContradiction BlockReason = "canon_contradiction"
	BlockTrivializingStakes BlockReason = "trivializing_stakes"
)
