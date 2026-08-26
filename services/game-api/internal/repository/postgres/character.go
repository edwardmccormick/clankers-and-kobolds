package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type CharacterRepo struct {
	db db.DBTX
}

func NewCharacterRepo(pool *pgxpool.Pool) *CharacterRepo {
	return &CharacterRepo{db: pool}
}

func NewCharacterRepoFromTx(tx db.DBTX) *CharacterRepo {
	return &CharacterRepo{db: tx}
}

func (r *CharacterRepo) Create(ctx context.Context, c *domain.PlayerCharacter) error {
	attrsJSON, _ := json.Marshal(c.Attributes)
	skillsJSON, _ := json.Marshal(c.Skills)
	equipJSON, _ := json.Marshal(c.Equipment)
	condJSON, _ := json.Marshal(c.Conditions)
	return r.db.QueryRow(ctx,
		`INSERT INTO characters (campaign_id, name, backstory, ancestry, class_name, level, hp_current, hp_max, armor_class, attributes, skills, equipment, conditions, scene_id, zone_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15) RETURNING id`,
		c.CampaignID, c.Name, c.Backstory, c.Ancestry, c.ClassName, c.Level,
		c.HP.Current, c.HP.Max, c.ArmorClass,
		attrsJSON, skillsJSON, equipJSON, condJSON,
		c.Position.SceneID, c.Position.ZoneID,
	).Scan(&c.ID)
}

func (r *CharacterRepo) Get(ctx context.Context, id string) (*domain.PlayerCharacter, error) {
	c := &domain.PlayerCharacter{}
	var attrsJSON, skillsJSON, equipJSON, condJSON []byte
	err := r.db.QueryRow(ctx,
		`SELECT id, campaign_id, name, backstory, ancestry, class_name, level, hp_current, hp_max, armor_class,
		        attributes, skills, equipment, conditions, scene_id, zone_id
		 FROM characters WHERE id = $1`, id,
	).Scan(
		&c.ID, &c.CampaignID, &c.Name, &c.Backstory, &c.Ancestry, &c.ClassName, &c.Level,
		&c.HP.Current, &c.HP.Max, &c.ArmorClass,
		&attrsJSON, &skillsJSON, &equipJSON, &condJSON,
		&c.Position.SceneID, &c.Position.ZoneID,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(attrsJSON, &c.Attributes)
	json.Unmarshal(skillsJSON, &c.Skills)
	json.Unmarshal(equipJSON, &c.Equipment)
	json.Unmarshal(condJSON, &c.Conditions)
	return c, nil
}

func (r *CharacterRepo) Update(ctx context.Context, c *domain.PlayerCharacter) error {
	attrsJSON, _ := json.Marshal(c.Attributes)
	skillsJSON, _ := json.Marshal(c.Skills)
	equipJSON, _ := json.Marshal(c.Equipment)
	condJSON, _ := json.Marshal(c.Conditions)
	_, err := r.db.Exec(ctx,
		`UPDATE characters SET name=$1, level=$2, hp_current=$3, hp_max=$4, armor_class=$5,
		 attributes=$6, skills=$7, equipment=$8, conditions=$9, scene_id=$10, zone_id=$11
		 WHERE id=$12`,
		c.Name, c.Level, c.HP.Current, c.HP.Max, c.ArmorClass,
		attrsJSON, skillsJSON, equipJSON, condJSON,
		c.Position.SceneID, c.Position.ZoneID, c.ID,
	)
	return err
}

func (r *CharacterRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.PlayerCharacter, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, name, backstory, ancestry, class_name, level, hp_current, hp_max, armor_class,
		        attributes, skills, equipment, conditions, scene_id, zone_id
		 FROM characters WHERE campaign_id = $1`, campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chars []domain.PlayerCharacter
	for rows.Next() {
		c := domain.PlayerCharacter{}
		var attrsJSON, skillsJSON, equipJSON, condJSON []byte
		if err := rows.Scan(
			&c.ID, &c.CampaignID, &c.Name, &c.Backstory, &c.Ancestry, &c.ClassName, &c.Level,
			&c.HP.Current, &c.HP.Max, &c.ArmorClass,
			&attrsJSON, &skillsJSON, &equipJSON, &condJSON,
			&c.Position.SceneID, &c.Position.ZoneID,
		); err != nil {
			return nil, err
		}
		json.Unmarshal(attrsJSON, &c.Attributes)
		json.Unmarshal(skillsJSON, &c.Skills)
		json.Unmarshal(equipJSON, &c.Equipment)
		json.Unmarshal(condJSON, &c.Conditions)
		chars = append(chars, c)
	}
	return chars, rows.Err()
}
