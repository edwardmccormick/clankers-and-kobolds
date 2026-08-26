package context

import (
	"fmt"
	"strings"
	"sync"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type SceneCache struct {
	mu      sync.RWMutex
	entries map[string]*CachedScene
}

type CachedScene struct {
	VisibleFacts     []string
	InteractableObjs []string
	PossibleExits    []string
	AvailableNPCs    []string
	ToneHints        []string
}

func NewSceneCache() *SceneCache {
	return &SceneCache{entries: make(map[string]*CachedScene)}
}

func (c *SceneCache) Get(sceneID string) *CachedScene {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.entries[sceneID]
}

func (c *SceneCache) Invalidate(sceneID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, sceneID)
}

func (c *SceneCache) Precompute(scene *domain.Scene) *CachedScene {
	cached := &CachedScene{}

	for _, f := range scene.VisibleFacts {
		cached.VisibleFacts = append(cached.VisibleFacts, f)
	}

	for _, o := range scene.Objects {
		cached.InteractableObjs = append(cached.InteractableObjs,
			fmt.Sprintf("%s [%s]", o.Name, strings.Join(o.Tags, ", ")))
	}

	for _, e := range scene.Exits {
		dir := e.Direction
		if e.Locked {
			dir += " (locked)"
		}
		cached.PossibleExits = append(cached.PossibleExits, dir)
	}

	for _, e := range scene.Entities {
		if e.Visible && e.KnownToPlayer && (e.Kind == "npc" || e.Kind == "ally") {
			cached.AvailableNPCs = append(cached.AvailableNPCs,
				fmt.Sprintf("%s (%s)", e.Name, e.Disposition))
		}
	}

	if scene.SensoryDescription.Atmosphere != nil {
		cached.ToneHints = append(cached.ToneHints, scene.SensoryDescription.Atmosphere...)
	}

	c.mu.Lock()
	c.entries[scene.ID] = cached
	c.mu.Unlock()

	return cached
}

func (cs *CachedScene) Summary() string {
	var b strings.Builder
	if len(cs.VisibleFacts) > 0 {
		fmt.Fprintf(&b, "Facts: %s\n", strings.Join(cs.VisibleFacts, "; "))
	}
	if len(cs.InteractableObjs) > 0 {
		fmt.Fprintf(&b, "Objects: %s\n", strings.Join(cs.InteractableObjs, "; "))
	}
	if len(cs.PossibleExits) > 0 {
		fmt.Fprintf(&b, "Exits: %s\n", strings.Join(cs.PossibleExits, ", "))
	}
	if len(cs.AvailableNPCs) > 0 {
		fmt.Fprintf(&b, "NPCs: %s\n", strings.Join(cs.AvailableNPCs, ", "))
	}
	return b.String()
}
