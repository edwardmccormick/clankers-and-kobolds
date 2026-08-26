package boundary

import (
	"context"
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestCheck_NilIntent_ReturnsKnown(t *testing.T) {
	d := NewDetector(nil)
	result, err := d.Check(context.Background(), "", "", "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.BoundaryKnown {
		t.Errorf("expected known, got %s", result.Status)
	}
}

func TestCheck_KnownAction_TargetEntity(t *testing.T) {
	d := NewDetector(nil)
	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "attack", TargetEntityIDs: []string{"ent_goblin"}},
		},
	}
	result, err := d.Check(context.Background(), "", "", "", intent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.BoundaryKnown {
		t.Errorf("expected known for action targeting existing entity, got %s", result.Status)
	}
}

func TestCheck_KnownAction_Talk(t *testing.T) {
	d := NewDetector(nil)
	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "talk"},
		},
	}
	result, err := d.Check(context.Background(), "", "", "", intent)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != domain.BoundaryKnown {
		t.Errorf("expected known for talk action, got %s", result.Status)
	}
}

func TestBoundaryStatus_Values(t *testing.T) {
	statuses := []domain.BoundaryStatus{domain.BoundaryKnown, domain.BoundaryExpandable, domain.BoundaryBlocked}
	for _, s := range statuses {
		if s == "" {
			t.Error("boundary status should not be empty")
		}
	}
}
