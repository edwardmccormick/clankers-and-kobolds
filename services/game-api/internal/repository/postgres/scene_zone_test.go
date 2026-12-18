package postgres

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

// Needs a migrated database; everything is rolled back. Run with:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/repository/postgres/
func TestSceneUpdatePersistsNewZones(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)

	var sceneID string
	if err := tx.QueryRow(ctx, `SELECT scene_id FROM scene_zones LIMIT 1`).Scan(&sceneID); err != nil {
		t.Skipf("no seeded scene with zones: %v", err)
	}
	repo := &SceneRepo{db: tx}
	s, err := repo.Get(ctx, sceneID)
	if err != nil {
		t.Fatal(err)
	}
	old := s.Zones[0].ID
	s.Zones[0].AdjacentZoneIDs = append(s.Zones[0].AdjacentZoneIDs, "zone_test_new")
	s.Zones = append(s.Zones, domain.SceneZone{ID: "zone_test_new", SceneID: s.ID, Name: "Rafters", AdjacentZoneIDs: []string{old}, Tags: []string{"elevated"}})
	if err := repo.Update(ctx, s); err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(ctx, sceneID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Zones) != len(s.Zones) {
		t.Fatalf("got %d zones, want %d", len(got.Zones), len(s.Zones))
	}
	for _, z := range got.Zones {
		if z.ID == "zone_test_new" && !slices.Equal(z.Tags, []string{"elevated"}) {
			t.Errorf("tags lost: %+v", z)
		}
		if z.ID == old && !slices.Contains(z.AdjacentZoneIDs, "zone_test_new") {
			t.Errorf("link to the new zone lost: %+v", z)
		}
	}
}
