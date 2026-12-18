package moduleloader

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository/postgres"
)

type ImportResult struct {
	CampaignID   string   `json:"campaignId"`
	CharacterIDs []string `json:"characterIds"`
	SceneCount   int      `json:"sceneCount"`
}

type Loader struct {
	pool *pgxpool.Pool
}

func NewLoader(pool *pgxpool.Pool) *Loader {
	return &Loader{pool: pool}
}

func (l *Loader) Import(ctx context.Context, mod *domain.Module) (*ImportResult, error) {
	if err := validate(mod); err != nil {
		return nil, fmt.Errorf("module validation: %w", err)
	}

	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	campaignRepo := postgres.NewCampaignRepoFromTx(tx)
	sceneRepo := postgres.NewSceneRepoFromTx(tx)
	entityRepo := postgres.NewEntityRepoFromTx(tx)
	charRepo := postgres.NewCharacterRepoFromTx(tx)

	campaign := &domain.Campaign{
		Title:       mod.Campaign.Title,
		Preamble:    mod.Campaign.Preamble,
		Genre:       mod.Campaign.Genre,
		Ruleset:     mod.Campaign.Ruleset,
		Strictness:  mod.Campaign.Strictness,
		Tone:        mod.Campaign.Tone,
		TableConfig: mod.Campaign.TableConfig,
	}
	if err := campaignRepo.Create(ctx, campaign); err != nil {
		return nil, fmt.Errorf("create campaign: %w", err)
	}

	sceneSlugToID := make(map[string]string)
	zoneSlugToID := make(map[string]string)

	// Pass 1: create scenes (without resolved exit targets)
	for _, ms := range mod.Scenes {
		scene := &domain.Scene{
			CampaignID:         campaign.ID,
			Title:              ms.Title,
			Summary:            ms.Summary,
			SensoryDescription: ms.Sensory,
			Clocks:             convertClocks(ms.Clocks),
			HiddenFacts:        convertHiddenFacts(ms.HiddenFacts),
			VisibleFacts:       ms.VisibleFacts,
			Exits:              []domain.SceneExit{},
		}
		if err := sceneRepo.Create(ctx, scene); err != nil {
			return nil, fmt.Errorf("create scene %q: %w", ms.Slug, err)
		}
		sceneSlugToID[ms.Slug] = scene.ID
	}

	// Pass 2: create zones per scene
	for _, ms := range mod.Scenes {
		sceneID := sceneSlugToID[ms.Slug]
		for _, mz := range ms.Zones {
			zone := &domain.SceneZone{
				SceneID:     sceneID,
				Name:        mz.Name,
				Description: mz.Description,
				Tags:        mz.Tags,
			}
			if err := sceneRepo.CreateZone(ctx, zone); err != nil {
				return nil, fmt.Errorf("create zone %q: %w", mz.Slug, err)
			}
			zoneSlugToID[ms.Slug+"/"+mz.Slug] = zone.ID
		}
	}

	// Pass 3: update zone adjacency with resolved IDs, then update scene exits
	for _, ms := range mod.Scenes {
		sceneID := sceneSlugToID[ms.Slug]

		// Resolve exits
		var exits []domain.SceneExit
		for _, me := range ms.Exits {
			targetID, ok := sceneSlugToID[me.TargetScene]
			if !ok {
				return nil, fmt.Errorf("scene %q exit references unknown scene %q", ms.Slug, me.TargetScene)
			}
			exits = append(exits, domain.SceneExit{
				Direction:     me.Direction,
				TargetSceneID: targetID,
				Description:   me.Description,
				Locked:        me.Locked,
			})
		}

		scene := &domain.Scene{ID: sceneID, Exits: exits}
		// We only need to update exits; rewrite sensory/clocks/facts from original
		scene.SensoryDescription = ms.Sensory
		scene.Clocks = convertClocks(ms.Clocks)
		scene.HiddenFacts = convertHiddenFacts(ms.HiddenFacts)
		scene.VisibleFacts = ms.VisibleFacts
		if err := sceneRepo.Update(ctx, scene); err != nil {
			return nil, fmt.Errorf("update scene exits %q: %w", ms.Slug, err)
		}
	}

	// Scenes start with their exits resolved: refresh the snapshot that
	// "restart adventure" returns to (migration 011 took it at insert).
	if _, err := tx.Exec(ctx, `UPDATE scenes s SET initial = to_jsonb(s) - 'initial' WHERE campaign_id = $1`, campaign.ID); err != nil {
		return nil, fmt.Errorf("snapshot scenes: %w", err)
	}

	// Pass 4: create entities and objects
	for _, ms := range mod.Scenes {
		sceneID := sceneSlugToID[ms.Slug]

		for _, me := range ms.Entities {
			zoneID := resolveZone(zoneSlugToID, ms.Slug, me.Zone)
			entity := &domain.Entity{
				SceneID:       sceneID,
				Name:          me.Name,
				Kind:          me.Kind,
				Description:   me.Description,
				Disposition:   me.Disposition,
				CurrentZoneID: zoneID,
				Stats:         me.Stats,
				HP:            me.HP,
				Visible:       me.Visible,
				KnownToPlayer: me.KnownToPlayer,
				DialogueStyle: me.DialogueStyle,
				Goals:         me.Goals,
				Secrets:       me.Secrets,
				Conditions:    me.Conditions,
				Tactics:       me.Tactics,
			}
			if err := entityRepo.Create(ctx, entity); err != nil {
				return nil, fmt.Errorf("create entity %q: %w", me.Slug, err)
			}
		}

		for _, mo := range ms.Objects {
			zoneID := resolveZone(zoneSlugToID, ms.Slug, mo.Zone)
			obj := &domain.SceneObject{
				SceneID:       sceneID,
				Name:          mo.Name,
				Description:   mo.Description,
				CurrentZoneID: zoneID,
				Tags:          mo.Tags,
				State:         mo.State,
				Interactions:  mo.Interactions,
			}
			if err := sceneRepo.CreateObject(ctx, obj); err != nil {
				return nil, fmt.Errorf("create object %q: %w", mo.Slug, err)
			}
		}
	}

	// Pass 5: create characters from templates
	var charIDs []string
	for _, ct := range mod.CharacterTemplates {
		sceneID, ok := sceneSlugToID[ct.StartingScene]
		if !ok {
			return nil, fmt.Errorf("character %q references unknown scene %q", ct.Slug, ct.StartingScene)
		}
		zoneID := resolveZone(zoneSlugToID, ct.StartingScene, ct.StartingZone)
		char := &domain.PlayerCharacter{
			CampaignID: campaign.ID,
			Name:       ct.Name,
			Backstory:  ct.Backstory,
			Ancestry:   ct.Ancestry,
			ClassName:  ct.ClassName,
			Level:      ct.Level,
			HP:         ct.HP,
			ArmorClass: ct.ArmorClass,
			Attributes: ct.Attributes,
			Skills:     ct.Skills,
			Equipment:  ct.Equipment,
			Position: domain.CharacterPosition{
				SceneID: sceneID,
				ZoneID:  zoneID,
			},
		}
		if err := charRepo.Create(ctx, char); err != nil {
			return nil, fmt.Errorf("create character %q: %w", ct.Slug, err)
		}
		charIDs = append(charIDs, char.ID)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return &ImportResult{
		CampaignID:   campaign.ID,
		CharacterIDs: charIDs,
		SceneCount:   len(mod.Scenes),
	}, nil
}

func validate(mod *domain.Module) error {
	if mod.Campaign.Title == "" {
		return fmt.Errorf("campaign title is required")
	}
	if len(mod.Scenes) == 0 {
		return fmt.Errorf("at least one scene is required")
	}
	if len(mod.CharacterTemplates) == 0 {
		return fmt.Errorf("at least one character template is required")
	}
	slugs := make(map[string]bool)
	for _, s := range mod.Scenes {
		if s.Slug == "" {
			return fmt.Errorf("scene slug is required")
		}
		if slugs[s.Slug] {
			return fmt.Errorf("duplicate scene slug %q", s.Slug)
		}
		slugs[s.Slug] = true
	}
	return nil
}

func resolveZone(zoneSlugToID map[string]string, sceneSlug, zoneSlug string) string {
	if zoneSlug == "" {
		return ""
	}
	if id, ok := zoneSlugToID[sceneSlug+"/"+zoneSlug]; ok {
		return id
	}
	return ""
}

func convertClocks(mcs []domain.ModuleClock) []domain.Clock {
	clocks := make([]domain.Clock, len(mcs))
	for i, mc := range mcs {
		clocks[i] = domain.Clock{
			ID:          mc.Slug,
			Name:        mc.Name,
			Current:     mc.Current,
			Max:         mc.Max,
			Visible:     mc.Visible,
			TriggerDesc: mc.TriggerDescription,
		}
	}
	return clocks
}

func convertHiddenFacts(mhfs []domain.ModuleHiddenFact) []domain.HiddenFact {
	facts := make([]domain.HiddenFact, len(mhfs))
	for i, mhf := range mhfs {
		facts[i] = domain.HiddenFact{
			ID:              mhf.Slug,
			Content:         mhf.Content,
			RevealCondition: mhf.RevealCondition,
			Revealed:        mhf.Revealed,
		}
	}
	return facts
}
