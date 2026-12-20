import { apiBaseUrl } from './config';

// Characters live on the server.
//
// The sheet is the rule's own language — fivee's ability scores, the
// threshold's four characteristics — so the client does not build one. It
// picks an archetype from the catalogue the ruleset publishes and asks the
// server to make the character; the id the server returns is the one
// POST /sessions takes.

// Stat — one descriptor of a starting character. The label comes from the
// rule, not from the client: "внимание" for the threshold, "Str" for fivee.
export type Stat = { label: string; value: number };

// Archetype — a starting character of a ruleset, as the catalogue publishes it.
export type Archetype = {
  id: string;
  name: string;
  blurb: string;
  stats: Stat[];
  tags: string[];
};

// ArchetypeCatalogue — the archetypes of a ruleset.
export type ArchetypeCatalogue = {
  rule_name: string;
  stat_budget: number;
  stat_max: number;
  archetypes: Archetype[];
};

// Character — the character the server made.
export type Character = {
  id: string;
  name: string;
  ruleset: string;
  archetype: string;
  stats: Stat[];
  tags: string[];
};

export class CharactersError extends Error {
  status: number;
  constructor(status: number, message: string) { super(message); this.name = 'CharactersError'; this.status = status; }
}

async function req<T>(path: string, init: RequestInit, token: string): Promise<T> {
  const resp = await fetch(apiBaseUrl() + path, {
    ...init,
    headers: { ...(init.headers ?? {}), Authorization: 'Bearer ' + token },
  });
  if (!resp.ok) throw new CharactersError(resp.status, 'characters: ' + path + ' -> ' + resp.status);
  return (await resp.json()) as T;
}

// listArchetypes — the catalogue of a ruleset.
//
// The screen of character creation reads it from here rather than from its
// own fixture: the list of archetypes and the sheet that comes out of them
// are one and the same knowledge, and the two must not drift apart.
export async function listArchetypes(ruleset: string): Promise<ArchetypeCatalogue> {
  const resp = await fetch(apiBaseUrl() + '/rulesets/' + encodeURIComponent(ruleset) + '/archetypes');
  if (!resp.ok) throw new CharactersError(resp.status, 'characters: archetypes -> ' + resp.status);
  return (await resp.json()) as ArchetypeCatalogue;
}

// listCharacters — GET /characters: the caller's own characters from the server.
export async function listCharacters(token: string): Promise<Character[]> {
  const raw = await req<Array<{
    id: string; name: string; ruleset: string; archetype: string;
  }>>('/characters', { method: 'GET' }, token);
  return (raw ?? []).map((r) => ({
    id: r.id, name: r.name, ruleset: r.ruleset,
    archetype: r.archetype, stats: [], tags: [],
  }));
}

// CharacterSheet — the full sheet of one character, as the server holds it.
//
// The sheet is the rule's own language (fivee's ability scores, the
// threshold's four characteristics), so the client draws what it is given and
// invents nothing.
export type CharacterSheet = {
  id: string;
  name: string;
  ruleset: string;
  archetype: string;
  stats: Stat[];
  tags: string[];
  /** The raw sheet — opaque to the client, drawn as the rule's own data. */
  sheet?: unknown;
};

// getCharacter — GET /characters/{id}: the sheet of one character.
//
// The server answers 404 for a character the caller does not own: the sheet is
// the character's own, and the owner's list is the only way in.
export async function getCharacter(token: string, id: string): Promise<CharacterSheet> {
  const raw = await req<{
    id: string; name: string; ruleset: string; archetype: string;
    stats: Stat[]; tags: string[]; sheet?: unknown;
  }>('/characters/' + encodeURIComponent(id), { method: 'GET' }, token);
  return {
    id: raw.id, name: raw.name, ruleset: raw.ruleset,
    archetype: raw.archetype, stats: raw.stats ?? [], tags: raw.tags ?? [],
    sheet: raw.sheet,
  };
}

// createCharacter — POST /characters: make the character on the server.
//
// The archetype is an id, not a sheet. A sheet sent from here would be the
// client deciding what a character is, and the server would have to trust it.
export async function createCharacter(
  token: string,
  name: string,
  ruleset: string,
  archetype: string,
): Promise<Character> {
  const raw = await req<{
    id: string; name: string; ruleset: string; archetype: string;
    stats: Stat[]; tags: string[];
  }>('/characters', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, ruleset, archetype }),
  }, token);
  return {
    id: raw.id, name: raw.name, ruleset: raw.ruleset,
    archetype: raw.archetype, stats: raw.stats ?? [], tags: raw.tags ?? [],
  };
}
