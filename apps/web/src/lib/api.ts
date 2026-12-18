const API_BASE = "/api";

let authToken: string | null = localStorage.getItem("auth_token");

export function setAuthToken(token: string | null) {
  authToken = token;
  if (token) {
    localStorage.setItem("auth_token", token);
  } else {
    localStorage.removeItem("auth_token");
  }
}

export function getAuthToken(): string | null {
  return authToken;
}

function authHeaders(): Record<string, string> {
  const headers: Record<string, string> = {};
  if (authToken) {
    headers["Authorization"] = `Bearer ${authToken}`;
  }
  return headers;
}

async function fetchJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, { headers: authHeaders() });
  if (!res.ok) {
    throw new Error(`API error: ${res.status} ${res.statusText}`);
  }
  return res.json();
}

export interface Campaign {
  id: string;
  title: string;
  preamble?: string;
  genre: string;
  ruleset: string;
  strictness: string;
  tone: { grit: number; humor: number; lethality: number; heroism: number };
  createdAt: string;
}

export interface HitPoints {
  current: number;
  max: number;
}

export interface EquipmentItem {
  name: string;
  tags: string[];
  equipped: boolean;
}

export interface Condition {
  name: string;
  source?: string;
  duration?: number;
}

export interface PlayerCharacter {
  id: string;
  campaignId: string;
  name: string;
  backstory?: string;
  ancestry?: string;
  className?: string;
  level: number;
  hp: HitPoints;
  armorClass: number;
  attributes: {
    strength: number;
    dexterity: number;
    constitution: number;
    intelligence: number;
    wisdom: number;
    charisma: number;
  };
  skills: Record<string, number>;
  equipment: EquipmentItem[];
  conditions: Condition[];
  position: { sceneId: string; zoneId: string };
}

export interface SceneZone {
  id: string;
  sceneId: string;
  name: string;
  description: string;
  adjacentZoneIds: string[];
  tags: string[];
}

export interface SceneExit {
  direction: string;
  targetSceneId: string;
  description: string;
  locked: boolean;
}

export interface Entity {
  id: string;
  sceneId: string;
  name: string;
  kind: "pc" | "ally" | "npc" | "enemy" | "creature";
  description: string;
  disposition: string;
  currentZoneId: string;
  hp?: HitPoints;
  visible: boolean;
  knownToPlayer: boolean;
  conditions: Condition[];
}

export interface SceneObject {
  id: string;
  name: string;
  description: string;
  currentZoneId: string;
  tags: string[];
}

export interface Scene {
  id: string;
  campaignId: string;
  title: string;
  summary: string;
  sensoryDescription: {
    sight: string[];
    sound: string[];
    smell: string[];
    atmosphere: string[];
  };
  zones: SceneZone[];
  entities: Entity[];
  objects: SceneObject[];
  exits: SceneExit[];
  visibleFacts: string[];
}

export interface GameMessage {
  id: string;
  turnId: string;
  speaker: string;
  speakerName?: string;
  entityId?: string;
  content: string;
  visibility: string;
  createdAt: string;
}

export interface SubmitTurnRequest {
  campaignId: string;
  characterId: string;
  sceneId: string;
  say?: string;
  do?: string;
}

export interface RollEvent {
  id: string;
  formula: string;
  rolls: number[];
  modifier: number;
  total: number;
  natural?: number;
  purpose: string;
}

export interface SubmitTurnResponse {
  turnId: string;
  messages: GameMessage[];
  rollEvents: RollEvent[];
  stateEvents: unknown[];
}

export interface GMChatRequest {
  campaignId: string;
  characterId: string;
  sceneId: string;
  question: string;
}

export interface GMChatResponse {
  response: string;
  mechanicalHint?: string;
  suggestedAction?: string;
}

export interface DMInquiryRequest {
  campaignId: string;
  characterId: string;
  sceneId: string;
  question: string;
}

export interface SuggestedAction {
  label: string;
  description: string;
  actionType: string;
}

export interface ProposedCheck {
  ability: string;
  skill?: string;
  dc?: number;
  difficulty: string;
  rationale: string;
}

export interface DMContract {
  id: string;
  campaignId: string;
  sceneId: string;
  scope: string;
  expiresOn: string;
  playerPrompt: string;
  dmResponse: string;
  proposedChecks: ProposedCheck[];
  constraints: string[];
  caveats: string[];
  active: boolean;
  createdAt: string;
}

export interface DMInquiryResponse {
  inquiryId: string;
  inquiryType: string;
  messages: GameMessage[];
  contracts?: DMContract[];
  suggestedActions?: SuggestedAction[];
}

export interface DevSceneInfo {
  id: string;
  title: string;
  zones: { id: string; name: string }[];
}

export interface CostSummary {
  totalCostUsd: number;
  totalInputTokens: number;
  totalOutputTokens: number;
  callCount: number;
}

export interface CostSummaryResponse {
  total: CostSummary;
  byUseCase: Record<string, CostSummary>;
}

export interface CostEvent {
  id: string;
  campaignId: string;
  turnId?: string;
  useCase: string;
  provider: string;
  model: string;
  inputTokens: number;
  outputTokens: number;
  costUsd: number;
  latencyMs: number;
  success: boolean;
  errorType?: string;
  createdAt: string;
}

export interface DevEntityPatch {
  visible?: boolean;
  disposition?: string;
  hpCurrent?: number;
  zoneId?: string;
}

export interface GameEvent {
  id: string;
  turnId: string;
  type: string;
  payload: unknown;
  createdAt: string;
}

async function putJSON<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json", ...authHeaders() },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(`API error: ${res.status} ${res.statusText}`);
  }
  return res.json();
}

async function postJSON<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...authHeaders() },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    let detail = res.statusText;
    try {
      const errBody = await res.json();
      if (errBody.error) detail = errBody.error;
    } catch { /* ignore parse failure */ }
    throw new Error(`API error: ${res.status} — ${detail}`);
  }
  return res.json();
}

export interface AuthUser {
  id: string;
  email: string;
  displayName: string;
  plan: string;
}

export interface AuthResponse {
  token: string;
  user: AuthUser;
}

export interface PlanLimits {
  adventureActionsDay: number;
  dmInquiriesDay: number;
  builderCreditsMonth: number;
  imageCreditsMonth: number;
  proceduralBranchesDay: number;
  richNarration: boolean;
  byoKeysEnabled: boolean;
}

export interface UsageSummary {
  plan: string;
  limits: PlanLimits;
  today: Record<string, number>;
}

export interface ImportModuleResult {
  campaignId: string;
  characterIds: string[];
  sceneCount: number;
}

export interface GenerateProgressEvent {
  stage: string;
  message: string;
  progress: number;
  batchIdx?: number;
  batchTotal?: number;
}

export function generateAdventure(
  prompt: string,
  onProgress: (evt: GenerateProgressEvent) => void,
  onComplete: (module: unknown) => void,
  onError: (err: string) => void,
): AbortController {
  const controller = new AbortController();
  fetch(`${API_BASE}/modules/generate`, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...authHeaders() },
    body: JSON.stringify({ prompt }),
    signal: controller.signal,
  }).then(async (res) => {
    if (!res.ok || !res.body) {
      onError(`API error: ${res.status}`);
      return;
    }
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buffer = "";
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split("\n");
      buffer = lines.pop() ?? "";
      let eventType = "";
      for (const line of lines) {
        if (line.startsWith("event: ")) {
          eventType = line.slice(7).trim();
        } else if (line.startsWith("data: ")) {
          const data = JSON.parse(line.slice(6));
          if (eventType === "progress") onProgress(data);
          else if (eventType === "complete") onComplete(data);
          else if (eventType === "error") onError(data.error ?? "Unknown error");
          eventType = "";
        }
      }
    }
  }).catch((e) => {
    if (e.name !== "AbortError") onError(e.message);
  });
  return controller;
}

export const api = {
  // Auth
  register: (email: string, displayName: string, password: string) =>
    postJSON<AuthResponse>("/auth/register", { email, displayName, password }),
  login: (email: string, password: string) =>
    postJSON<AuthResponse>("/auth/login", { email, password }),
  logout: () => postJSON<{ message: string }>("/auth/logout", {}),
  getMe: () => fetchJSON<AuthUser>("/auth/me"),

  listCampaigns: () => fetchJSON<Campaign[]>("/campaigns"),
  importModule: (module: unknown) => postJSON<ImportModuleResult>("/modules/import", module),
  createCharacter: (campaignId: string, char: Omit<PlayerCharacter, "id" | "campaignId">) =>
    postJSON<PlayerCharacter>(`/campaigns/${campaignId}/characters`, char),
  getCampaign: (id: string) => fetchJSON<Campaign>(`/campaigns/${id}`),
  restartCampaign: async (id: string): Promise<void> => {
    const res = await fetch(`${API_BASE}/campaigns/${id}/restart`, { method: "POST", headers: authHeaders() });
    if (!res.ok) {
      const body = await res.json().catch(() => null);
      throw new Error(body?.error ?? `API error: ${res.status}`);
    }
  },
  getCharacters: (campaignId: string) =>
    fetchJSON<PlayerCharacter[]>(`/campaigns/${campaignId}/characters`),
  getCharacter: (id: string) => fetchJSON<PlayerCharacter>(`/characters/${id}`),
  getScene: (id: string) => fetchJSON<Scene>(`/scenes/${id}`),
  getMessages: (campaignId: string) =>
    fetchJSON<GameMessage[]>(`/campaigns/${campaignId}/messages`),
  submitTurn: (req: SubmitTurnRequest) =>
    postJSON<SubmitTurnResponse>("/turns", req),
  getEvents: (campaignId: string) =>
    fetchJSON<GameEvent[]>(`/campaigns/${campaignId}/events`),
  askGM: (req: GMChatRequest) =>
    postJSON<GMChatResponse>("/gm-chat", req),
  askDM: (req: DMInquiryRequest) =>
    postJSON<DMInquiryResponse>("/dm-inquiries", req),
  getActiveContracts: (campaignId: string, sceneId: string) =>
    fetchJSON<DMContract[]>(`/campaigns/${campaignId}/contracts?sceneId=${sceneId}`),

  // Dev endpoints
  devListScenes: (campaignId: string) =>
    fetchJSON<DevSceneInfo[]>(`/dev/campaigns/${campaignId}/scenes`),
  devMoveCharacter: (characterId: string, sceneId: string, zoneId: string) =>
    putJSON<{ position: { sceneId: string; zoneId: string } }>(
      `/dev/characters/${characterId}/position`,
      { sceneId, zoneId }
    ),
  devUpdateCharacterHP: (characterId: string, hpCurrent: number) =>
    putJSON<{ hp: { current: number; max: number } }>(
      `/dev/characters/${characterId}/hp`,
      { hpCurrent }
    ),
  devUpdateEntity: (entityId: string, patch: DevEntityPatch) =>
    putJSON<Entity>(`/dev/entities/${entityId}`, patch),

  // Cost endpoints
  getCostSummary: (campaignId: string) =>
    fetchJSON<CostSummaryResponse>(`/campaigns/${campaignId}/costs`),
  getCostEvents: (campaignId: string, limit = 100) =>
    fetchJSON<CostEvent[]>(`/campaigns/${campaignId}/costs/events?limit=${limit}`),

  // Usage endpoints
  getUsageSummary: () => fetchJSON<UsageSummary>("/usage"),
};
