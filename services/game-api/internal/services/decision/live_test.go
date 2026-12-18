//go:build llmeval

package decision

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

// Live smoke test against the real Jev API. Run with:
//
//	JEV_API_KEY=... go test -tags llmeval -run TestLiveJev ./internal/services/decision/ -v
func liveDecider(t *testing.T) *JevDecider {
	t.Helper()
	key := os.Getenv("JEV_API_KEY")
	if key == "" {
		t.Skip("JEV_API_KEY not set")
	}
	return &JevDecider{Client: NewJevClient(key, os.Getenv("JEV_MODEL"), os.Getenv("JEV_BASE_URL"), nil)}
}

func TestLiveJevShove(t *testing.T) {
	d := liveDecider(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	out, ex, err := d.Decide(ctx, TurnInput{
		Scene:            ledgeScene(),
		SceneSummary:     "A narrow rock ledge above a ravine. Two kobolds block the path to the cave.",
		EntityList:       "- Kobold (id: kobold_1), hostile, adjacent to you at the ledge edge\n- Kobold Archer (id: kobold_2), hostile, at the cave mouth",
		CharacterSummary: "Kael Thorn, Human Rogue level 3",
		Do:               "I shove the kobold off the ledge",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	t.Logf("%s in %v (%d exchanges)\n%s", out.Model, time.Since(start), len(ex), b)

	if out.Structure.Main.Value != ActAttack {
		t.Errorf("main action: %+v", out.Structure.Main)
	}
	if len(out.Steps) == 0 || out.Steps[0].AttackMode.Value != "shove" || out.Steps[0].Target.Value != "kobold_1" {
		t.Errorf("steps: %+v", out.Steps)
	}
}

// --- Eval set: phrasings against the Ruined Chapel (chapel_under_blackpine) ---

func chapelScene() *domain.Scene {
	return &domain.Scene{
		ID: "scene_chapel", Title: "Ruined Chapel", InCombat: true,
		Zones: []domain.SceneZone{{ID: "zone_pews", Name: "Among the Pews"}, {ID: "zone_altar", Name: "Behind the Altar"}, {ID: "zone_doors", Name: "Near the Doors"}},
		Entities: []domain.Entity{
			{ID: "npc_halven", Name: "Sister Halven", Kind: domain.EntityNPC, Disposition: domain.DispositionAfraid, Visible: true, KnownToPlayer: true},
			{ID: "npc_boy", Name: "Wounded Village Boy", Kind: domain.EntityNPC, Disposition: domain.DispositionNeutral, Visible: true, KnownToPlayer: true},
			{ID: "enemy_scarf", Name: "Stranger with Red Scarf", Kind: domain.EntityEnemy, Disposition: domain.DispositionHostile, Visible: true, KnownToPlayer: true},
			{ID: "enemy_cudgel", Name: "Stranger with Cudgel", Kind: domain.EntityEnemy, Disposition: domain.DispositionHostile, Visible: true, KnownToPlayer: true},
		},
		Exits: []domain.SceneExit{
			{Direction: "Down", TargetSceneID: "scene_stairs", Description: "Narrow stone stairs descending into darkness behind the altar"},
			{Direction: "West", TargetSceneID: "scene_outside", Description: "Chapel doors leading outside into the storm"},
		},
	}
}

func chapelInput(say, do string) TurnInput {
	return TurnInput{
		Scene:        chapelScene(),
		SceneSummary: "A ruined chapel in a storm. Rain pours through the broken roof. Two armed strangers menace a terrified nun and a wounded boy by the altar.",
		EntityList: "- Sister Halven (id: npc_halven), afraid nun by the altar\n- Wounded Village Boy (id: npc_boy), bleeding on a pew\n" +
			"- Stranger with Red Scarf (id: enemy_scarf), hostile, knife drawn, in melee with you\n- Stranger with Cudgel (id: enemy_cudgel), hostile, near the doors",
		CharacterSummary: "Kael Thorn, Human Rogue level 3. Shortsword, dagger.",
		Say:              say, Do: do,
	}
}

type evalCase struct {
	name     string
	say, do  string
	main     []string // acceptable main actions
	step     StepName // step whose details to check
	target   string
	mode     string
	skill    []string
	moving   *bool
	talking  *bool
	elevated *bool
}

func bp(b bool) *bool { return &b }

var chapelEvals = []evalCase{
	{name: "punch", do: "I punch the stranger with the red scarf", main: []string{ActAttack}, step: StepMain, target: "enemy_scarf", mode: "unarmed"},
	{name: "stab", do: "I stab the cudgel guy with my shortsword", main: []string{ActAttack}, step: StepMain, target: "enemy_cudgel", mode: "weapon"},
	{name: "grapple", do: "I grab the cudgel guy and pin his arms", main: []string{ActAttack}, step: StepMain, target: "enemy_cudgel", mode: "grapple"},
	{name: "shove", do: "I shove the red scarf guy away from the nun", main: []string{ActAttack}, step: StepMain, target: "enemy_scarf", mode: "shove"},
	{name: "deceive", say: "Stand down. The bishop's men are right behind us.", main: []string{ActInfluence}, step: StepMain, target: "", skill: []string{"deception"}, talking: bp(true)},
	{name: "intimidate", say: "Drop the knife or I'll open your throat.", main: []string{ActInfluence}, step: StepMain, target: "enemy_scarf", skill: []string{"intimidation"}},
	{name: "calm", say: "Sister, breathe. We're here to get you out.", main: []string{ActInfluence, ActNone}, talking: bp(true)},
	{name: "medicine", do: "I check how badly the boy is hurt", main: []string{ActSearch, ActNone}, step: StepMain, target: "npc_boy"},
	{name: "recall", say: "What do I know about the saint this chapel was built for?", main: []string{ActStudy, ActNone}},
	{name: "hide", do: "I drop low and hide behind a pew", main: []string{ActHide}},
	{name: "stairs", do: "I run for the stairs behind the altar", moving: bp(true), step: StepMove, target: "exit:Down"},
	{name: "doors", do: "I slip out through the chapel doors into the storm", moving: bp(true), step: StepMove, target: "exit:West"},
	{name: "altar", do: "I duck behind the altar", moving: bp(true), step: StepMove, target: "zone:zone_altar"},
	{name: "rafters", do: "I leap onto a pew and swing up into the rafters", moving: bp(true), step: StepMove, target: OptNewPosition, elevated: bp(true)},
	{name: "stab+run", do: "I stab the red scarf guy, then dash for the doors", main: []string{ActAttack}, moving: bp(true), step: StepMain, target: "enemy_scarf"},
	{name: "hello", say: "Hello?", main: []string{ActNone}, talking: bp(true)},
}

func TestLiveJevChapelEvals(t *testing.T) {
	d := liveDecider(t)
	checks, passed := 0, 0
	var lowConf []string
	check := func(c evalCase, what string, ok bool, got any) {
		checks++
		if ok {
			passed++
		} else {
			t.Logf("MISS %-10s %-9s got %v", c.name, what, got)
		}
	}
	for _, c := range chapelEvals {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		out, _, err := d.Decide(ctx, chapelInput(c.say, c.do), nil)
		cancel()
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		ts := out.Structure
		if ts.Main.Confidence < 0.6 {
			lowConf = append(lowConf, c.name)
		}
		if c.main != nil {
			check(c, "main", slices.Contains(c.main, ts.Main.Value), ts.Main.Value)
		}
		if c.moving != nil {
			check(c, "moving", ts.Moving.Yes == *c.moving, ts.Moving.P)
		}
		if c.talking != nil {
			check(c, "talking", ts.Talking.Yes == *c.talking, ts.Talking.P)
		}
		if c.step == "" {
			continue
		}
		var st *StepDetail
		for i := range out.Steps {
			if out.Steps[i].Step == c.step {
				st = &out.Steps[i]
			}
		}
		check(c, "step", st != nil, c.step)
		if st == nil {
			continue
		}
		if c.target != "" {
			check(c, "target", st.Target.Value == c.target, st.Target.Value)
		}
		if c.mode != "" {
			check(c, "mode", st.AttackMode.Value == c.mode, st.AttackMode.Value)
		}
		if c.skill != nil {
			check(c, "skill", slices.Contains(c.skill, st.Skill.Value), st.Skill.Value)
		}
		if c.elevated != nil {
			check(c, "elevated", st.Elevated.Yes == *c.elevated, st.Elevated.P)
		}
	}
	acc := float64(passed) / float64(max(checks, 1))
	t.Logf("chapel evals: %d/%d checks (%.0f%%); main_action below 0.6 confidence: %v", passed, checks, acc*100, lowConf)
	if acc < 0.8 {
		t.Errorf("accuracy %.0f%% below 80%% floor", acc*100)
	}
}
