package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

// Like TestSceneUpdatePersistsNewZones: needs TEST_DATABASE_URL, rolls back.
func TestRestartPutsCampaignBackToTheStart(t *testing.T) {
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
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	camps, scenes, ents, chars := &CampaignRepo{db: tx}, &SceneRepo{db: tx}, &EntityRepo{db: tx}, &CharacterRepo{db: tx}
	msgs, mems := &MessageRepo{db: tx}, &MemoryRepo{db: tx}

	camp := &domain.Campaign{Title: "T", Genre: "fantasy", Ruleset: "mvp_fantasy", Strictness: "balanced"}
	must(camps.Create(ctx, camp))
	hall, cave := &domain.Scene{CampaignID: camp.ID, Title: "Hall"}, &domain.Scene{CampaignID: camp.ID, Title: "Cave"}
	must(scenes.Create(ctx, hall))
	must(scenes.Create(ctx, cave))
	zone := &domain.SceneZone{SceneID: hall.ID, Name: "Door"}
	must(scenes.CreateZone(ctx, zone))
	guard := &domain.Entity{SceneID: hall.ID, Name: "Guard", Kind: "enemy", Disposition: "hostile", HP: &domain.HitPoints{Current: 9, Max: 9}, Visible: true, KnownToPlayer: true}
	must(ents.Create(ctx, guard))
	pc := &domain.PlayerCharacter{CampaignID: camp.ID, Name: "P", Level: 1, HP: domain.HitPoints{Current: 12, Max: 12}, ArmorClass: 10, Position: domain.CharacterPosition{SceneID: hall.ID}}
	must(chars.Create(ctx, pc))

	// Someone who joined partway through, in the cave.
	late := &domain.PlayerCharacter{CampaignID: camp.ID, Name: "Late", Level: 1, HP: domain.HitPoints{Current: 5, Max: 5}, ArmorClass: 10, Position: domain.CharacterPosition{SceneID: cave.ID}}
	must(chars.Create(ctx, late))
	if _, err := tx.Exec(ctx, `UPDATE characters SET created_at = clock_timestamp() WHERE id = $1`, late.ID); err != nil {
		t.Fatal(err)
	}
	if list, err := scenes.ListByCampaign(ctx, camp.ID); err != nil || len(list) != 2 || list[0].ID != hall.ID {
		t.Errorf("the opening scene should be listed first: %+v %v", list, err)
	}

	// Play: kill the guard, invent a position, get hurt, walk away.
	// (NOW() is frozen inside this transaction, so the turn predates the restart.)
	guard.HP.Current, guard.Disposition, guard.Visible = 0, domain.DispositionDead, false
	must(ents.Update(ctx, guard))
	s, err := scenes.Get(ctx, hall.ID)
	must(err)
	s.VisibleFacts = []string{"the guard is dead"}
	s.Zones[0].AdjacentZoneIDs = []string{"zone_dynamic_restart_test"}
	s.Zones = append(s.Zones, domain.SceneZone{ID: "zone_dynamic_restart_test", SceneID: hall.ID, Name: "Rafters"})
	must(scenes.Update(ctx, s))
	pc.HP.Current, pc.Position.SceneID = 3, cave.ID
	pc.Conditions = []domain.Condition{{Name: "hidden"}}
	must(chars.Update(ctx, pc))
	turns := &TurnRepo{db: tx}
	turn, err := turns.Create(ctx, domain.SubmitTurnRequest{CampaignID: camp.ID, CharacterID: pc.ID, SceneID: hall.ID, Do: "stab"})
	must(err)
	must(msgs.Create(ctx, &domain.GameMessage{TurnID: turn.ID, Speaker: domain.SpeakerNarrator, Content: "old", Visibility: domain.VisibilityPlayer}))
	must(mems.Create(ctx, &domain.MemoryEntry{CampaignID: camp.ID, TurnID: turn.ID, Type: "journal", Content: "old"}))

	must(camps.Restart(ctx, camp.ID))

	e, err := ents.Get(ctx, guard.ID)
	must(err)
	if e.HP.Current != 9 || e.Disposition != "hostile" || !e.Visible {
		t.Errorf("guard not restored: %+v", e)
	}
	s, err = scenes.Get(ctx, hall.ID)
	must(err)
	if len(s.Zones) != 1 || len(s.Zones[0].AdjacentZoneIDs) != 0 || len(s.VisibleFacts) != 0 {
		t.Errorf("scene not restored: %+v", s)
	}
	c, err := chars.Get(ctx, pc.ID)
	must(err)
	if c.HP.Current != 12 || c.Position.SceneID != hall.ID || len(c.Conditions) != 0 {
		t.Errorf("character not restored: %+v", c)
	}
	if l, err := chars.Get(ctx, late.ID); err != nil || l.Position.SceneID != hall.ID {
		t.Errorf("latecomer should be back at the opening scene: %+v %v", l, err)
	}
	if got, err := msgs.ListByCampaign(ctx, camp.ID); err != nil || len(got) != 0 {
		t.Errorf("old messages still shown: %v %v", got, err)
	}
	if got, err := mems.ListByCampaign(ctx, camp.ID); err != nil || len(got) != 0 {
		t.Errorf("old memories still used: %v %v", got, err)
	}
	var kept int
	must(tx.QueryRow(ctx, `SELECT count(*) FROM turns WHERE campaign_id = $1`, camp.ID).Scan(&kept))
	if kept != 1 {
		t.Errorf("the turn log must be kept, got %d turns", kept)
	}
	// The new run's messages do show up.
	if _, err := tx.Exec(ctx, `UPDATE turns SET created_at = clock_timestamp() WHERE id = $1`, turn.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := msgs.ListByCampaign(ctx, camp.ID); err != nil || len(got) != 1 {
		t.Errorf("new run's messages missing: %v %v", got, err)
	}
}
