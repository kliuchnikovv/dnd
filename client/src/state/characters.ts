import { create } from 'zustand';
import AsyncStorage from '@react-native-async-storage/async-storage';

import { Character, Stat, listCharacters } from '../net/charactersClient';

// Ruleset — код правила, которым создан персонаж. Определяет, какой набор
// архетипов показывать (каталог приходит с сервера — см. net/charactersClient).
// "vignette" — виньеточный трек (ADR-0009): лист персонажа не читается,
// ruleset тут — просто гейт совместимости персонаж↔дело на POST /sessions
// (см. server/server.go: handleCreateSession).
export type Ruleset = 'threshold' | 'dnd5e' | 'vignette';

// CharacterRecord — персонаж на клиенте.
//
// Идёт от сервера: персонажа создаёт POST /characters, и его id — тот самый,
// который сервер примет в POST /sessions. Клиент сохраняет запись, чтобы
// список персонажей пережил перезапуск, но не придумывает id сам: тот, кто
// придумал бы, и придумал бы тот, о котором сервер не слышал.
export type CharacterRecord = {
  id: string;
  name: string;
  ruleset: Ruleset;
  archetypeId: string;
  stats: Stat[];
  tags: string[];
};

const STORAGE_KEY = 'dnd.characters.v1';

interface CharactersState {
  characters: CharacterRecord[];
  // add — записывает персонажа, созданного сервером, в стор и в хранилище.
  add: (c: Character) => Promise<CharacterRecord>;
  // getById — синхронный поиск по уже загруженному списку (без обращения к хранилищу).
  getById: (id: string) => CharacterRecord | undefined;
  // hydrate — загружает сохранённых персонажей из AsyncStorage при старте приложения.
  hydrate: () => Promise<void>;
  // fetchFromServer — получает персонажей с сервера (GET /characters) и
  // синхронизирует локальный кэш. Вызывается при логине и при открытии экрана выбора.
  fetchFromServer: (token: string) => Promise<void>;
}

async function persist(characters: CharacterRecord[]): Promise<void> {
  await AsyncStorage.setItem(STORAGE_KEY, JSON.stringify(characters));
}

export const useCharacters = create<CharactersState>((set, get) => ({
  characters: [],

  async add(c) {
    const character: CharacterRecord = {
      id: c.id,
      name: c.name,
      ruleset: c.ruleset as Ruleset,
      archetypeId: c.archetype,
      stats: c.stats ?? [],
      tags: c.tags ?? [],
    };
    const next = [...get().characters, character];
    set({ characters: next });
    await persist(next);
    return character;
  },

  getById(id) {
    return get().characters.find((c) => c.id === id);
  },

  async hydrate() {
    try {
      const raw = await AsyncStorage.getItem(STORAGE_KEY);
      if (!raw) return;
      const parsed = JSON.parse(raw) as CharacterRecord[];
      set({ characters: parsed });
    } catch {
      // Повреждённые/недоступные данные хранилища не должны ронять приложение —
      // остаёмся с пустым списком.
    }
  },

  async fetchFromServer(token: string) {
    try {
      const serverChars = await listCharacters(token);
      if (serverChars.length === 0) return;
      const serverRecords: CharacterRecord[] = serverChars.map((c) => ({
        id: c.id,
        name: c.name,
        ruleset: c.ruleset as Ruleset,
        archetypeId: c.archetype,
        stats: c.stats ?? [],
        tags: c.tags ?? [],
      }));
      // Мержим: сервер — источник истины, но локальные персонажи без id на
      // сервере (если такие есть) не выбрасываем.
      const existing = get().characters;
      const serverIds = new Set(serverRecords.map((r) => r.id));
      const localOnly = existing.filter((r) => !serverIds.has(r.id));
      const merged = [...serverRecords, ...localOnly];
      set({ characters: merged });
      await persist(merged);
    } catch {
      // Сервер недоступен — оставляем локальный кэш как есть.
    }
  },
}));
