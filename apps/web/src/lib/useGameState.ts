import { useEffect, useState, useCallback } from "react";
import { api } from "./api";
import type { Campaign, PlayerCharacter, Scene } from "./api";

export interface GameState {
  campaign: Campaign | null;
  character: PlayerCharacter | null;
  scene: Scene | null;
  loading: boolean;
  error: string | null;
  refreshScene: () => void;
  refreshCharacter: () => void;
  refreshAfterTurn: () => void;
}

export function useGameState(campaignId: string, characterId: string): GameState {
  const [campaign, setCampaign] = useState<Campaign | null>(null);
  const [character, setCharacter] = useState<PlayerCharacter | null>(null);
  const [scene, setScene] = useState<Scene | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadAll = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const camp = await api.getCampaign(campaignId);
      setCampaign(camp);

      const char = await api.getCharacter(characterId);
      setCharacter(char);

      const sc = await api.getScene(char.position.sceneId);
      setScene(sc);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load game state");
    } finally {
      setLoading(false);
    }
  }, [campaignId, characterId]);

  const refreshScene = useCallback(async () => {
    if (!character) return;
    try {
      const sc = await api.getScene(character.position.sceneId);
      setScene(sc);
    } catch (e) {
      console.error("Failed to refresh scene", e);
    }
  }, [character]);

  const refreshCharacter = useCallback(async () => {
    try {
      const char = await api.getCharacter(characterId);
      setCharacter(char);
    } catch (e) {
      console.error("Failed to refresh character", e);
    }
  }, [characterId]);

  const refreshAfterTurn = useCallback(async () => {
    try {
      const char = await api.getCharacter(characterId);
      setCharacter(char);
      const sc = await api.getScene(char.position.sceneId);
      setScene(sc);
    } catch (e) {
      console.error("Failed to refresh after turn", e);
    }
  }, [characterId]);

  useEffect(() => {
    loadAll();
  }, [loadAll]);

  return { campaign, character, scene, loading, error, refreshScene, refreshCharacter, refreshAfterTurn };
}
