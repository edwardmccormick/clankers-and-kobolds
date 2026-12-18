package state

import (
	"context"
	"errors"
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type fakeEntities struct {
	repository.EntityRepo
	updated []domain.Entity
}

func (f *fakeEntities) Update(_ context.Context, e *domain.Entity) error {
	f.updated = append(f.updated, *e)
	return nil
}

type fakeChars struct {
	repository.CharacterRepo
	updated int
}

func (f *fakeChars) Update(context.Context, *domain.PlayerCharacter) error { f.updated++; return nil }

type fakeScenes struct {
	repository.SceneRepo
	updated int
}

func (f *fakeScenes) Update(context.Context, *domain.Scene) error { f.updated++; return nil }

func newTestMutator() (*Mutator, *fakeEntities, *fakeChars, *fakeScenes) {
	e, c, s := &fakeEntities{}, &fakeChars{}, &fakeScenes{}
	return &Mutator{SceneRepo: s, CharRepo: c, EntityRepo: e}, e, c, s
}

func apply(t *testing.T, m *Mutator, scene *domain.Scene, pc *domain.PlayerCharacter, changes ...domain.StateChange) []domain.StateEvent {
	t.Helper()
	evs, err := m.Apply(context.Background(), "turn_1", scene, pc, &Outcome{Success: true, Plan: &domain.AdjudicationPlan{StateChanges: changes}})
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

func TestApplyConditionAddedToEntityAndPlayer(t *testing.T) {
	m, ents, chars, _ := newTestMutator()
	scene := &domain.Scene{Entities: []domain.Entity{{ID: "kobold_1", Name: "Kobold"}}}
	pc := &domain.PlayerCharacter{ID: "pc_1"}

	evs := apply(t, m, scene, pc,
		domain.StateChange{Type: "condition_added", TargetID: "kobold_1", NewValue: "prone"},
		domain.StateChange{Type: "condition_added", TargetID: "player", NewValue: "hidden"},
		domain.StateChange{Type: "condition_added", TargetID: "kobold_1", NewValue: "prone"}, // duplicate: no-op
	)
	if len(scene.Entities[0].Conditions) != 1 || scene.Entities[0].Conditions[0].Name != "prone" {
		t.Errorf("kobold conditions %+v", scene.Entities[0].Conditions)
	}
	if len(pc.Conditions) != 1 || pc.Conditions[0].Name != "hidden" {
		t.Errorf("pc conditions %+v", pc.Conditions)
	}
	if len(ents.updated) != 1 || chars.updated != 1 {
		t.Errorf("persist calls: entities=%d chars=%d", len(ents.updated), chars.updated)
	}
	if len(evs) != 2 {
		t.Errorf("duplicate condition should not emit an event; got %d events", len(evs))
	}
}

func TestApplyConditionRemoved(t *testing.T) {
	m, _, _, _ := newTestMutator()
	pc := &domain.PlayerCharacter{ID: "pc_1", Conditions: []domain.Condition{{Name: "hidden"}, {Name: "dodging"}}}
	apply(t, m, &domain.Scene{}, pc, domain.StateChange{Type: "condition_removed", TargetID: "player", NewValue: "hidden"})
	if len(pc.Conditions) != 1 || pc.Conditions[0].Name != "dodging" {
		t.Errorf("conditions %+v", pc.Conditions)
	}
}

func TestApplyZoneCreatedWithTagsThenAssigned(t *testing.T) {
	m, _, _, scenes := newTestMutator()
	scene := &domain.Scene{ID: "s1", Zones: []domain.SceneZone{{ID: "zone_floor", Name: "Floor"}}}
	pc := &domain.PlayerCharacter{ID: "pc_1", Position: domain.CharacterPosition{ZoneID: "zone_floor"}}

	apply(t, m, scene, pc,
		domain.StateChange{Type: "zone_created", Field: "zone_floor", NewValue: map[string]any{"name": "Chandelier", "tags": []string{"elevated"}}},
		domain.StateChange{Type: "zone_assigned", TargetID: "player", NewValue: "Chandelier"},
	)
	if len(scene.Zones) != 2 {
		t.Fatalf("zones %+v", scene.Zones)
	}
	z := scene.Zones[1]
	if z.Name != "Chandelier" || len(z.Tags) != 1 || z.Tags[0] != "elevated" || z.AdjacentZoneIDs[0] != "zone_floor" {
		t.Errorf("new zone %+v", z)
	}
	if pc.Position.ZoneID != z.ID {
		t.Errorf("player should be in the new zone, got %q", pc.Position.ZoneID)
	}
	if scenes.updated == 0 {
		t.Error("scene should be persisted")
	}
}

func (f *fakeScenes) Get(_ context.Context, id string) (*domain.Scene, error) {
	if id == "scene_crypt" {
		return &domain.Scene{ID: id}, nil
	}
	return nil, errors.New("not found")
}

func TestNewZoneBeatsOlderSimilarNameAndLinksBothWays(t *testing.T) {
	m, _, _, _ := newTestMutator()
	scene := &domain.Scene{ID: "s1", Zones: []domain.SceneZone{{ID: "zone_altar", Name: "Altar"}}}
	pc := &domain.PlayerCharacter{ID: "pc_1", Position: domain.CharacterPosition{ZoneID: "zone_altar"}}
	apply(t, m, scene, pc,
		domain.StateChange{Type: "zone_created", Field: "zone_altar", NewValue: map[string]any{"name": "Behind The Altar"}},
		domain.StateChange{Type: "zone_assigned", TargetID: "player", NewValue: "Behind The Altar"},
	)
	created := scene.Zones[1].ID
	if pc.Position.ZoneID != created {
		t.Errorf("player in %q, want the new zone %q", pc.Position.ZoneID, created)
	}
	if adj := scene.Zones[0].AdjacentZoneIDs; len(adj) != 1 || adj[0] != created {
		t.Errorf("old zone should link to the new one: %v", adj)
	}
}

func TestFailedSceneChangeEmitsNoEvent(t *testing.T) {
	m, _, _, _ := newTestMutator()
	scene := &domain.Scene{ID: "s1", Exits: []domain.SceneExit{{Direction: "west"}, {Direction: "down", TargetSceneID: "scene_crypt"}}}
	for _, target := range []string{"", "scene_deleted"} {
		pc := &domain.PlayerCharacter{ID: "pc_1", Position: domain.CharacterPosition{SceneID: "s1"}}
		evs := apply(t, m, scene, pc, domain.StateChange{Type: "scene_changed", TargetID: "player", Field: "sceneId", NewValue: target})
		if len(evs) != 0 || pc.Position.SceneID != "s1" {
			t.Errorf("target %q: events %+v, player in %q", target, evs, pc.Position.SceneID)
		}
	}
}
