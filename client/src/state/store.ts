import { create } from 'zustand';

import { TurnViewSource } from '../turnview/source';
import { createHavenSource } from '../mocks/haven/case';
import { TurnView } from '../turnview/types';

export type TabKey = 'session' | 'character' | 'journal' | 'party';

// Сессионный под-экран выводится ИЗ ДАННЫХ вида (какие поля заполнены), а не из интерпретации
// непрозрачного токена — клиент остаётся тонким: рисует то, что прислано.
export type SessionMode = 'scene' | 'dialogue' | 'map' | 'dossier';

export function sessionModeOf(view: TurnView): SessionMode {
    if (view.map) return 'map';
    if (view.objective?.surface) return 'dossier';
    // Диалог: игрок «внутри» разговора (присутствует как участник pc).
    if ((view.participants ?? []).some((w) => w.id === 'pc')) return 'dialogue';
    return 'scene';
}

interface AppState {
    tab: TabKey;
    setTab: (tab: TabKey) => void;
    source: TurnViewSource;
    setSource: (source: TurnViewSource) => void;
    /** chatId активной сессии — для мастер-чата. null вне сессии. */
    chatId: string | null;
    setChatId: (id: string | null) => void;
    /**
     * id персонажа активной сессии — по нему вкладка «Персонаж» берёт лист
     * (GET /characters/{id}). null вне сессии.
     *
     * Сервер сессии character_id не хранит (см. dnd#66: SessionRecord не
     * знает ни ruleset, ни персонажа), поэтому id живёт на клиенте — там, где
     * он был выбран при старте сессии.
     */
    characterId: string | null;
    setCharacterId: (id: string | null) => void;
}

// source по умолчанию — createHavenSource() (дев/офлайн-фикстура). Прод-путь
// для игры подменяет его на NetSource (SessionScreen-контейнер) через
// setSource() при выборе/старте сессии.
export const useAppStore = create<AppState>((set) => ({
    tab: 'session',
    setTab: (tab) => set({ tab }),
    source: createHavenSource(),
    setSource: (source) => set({ source }),
    chatId: null,
    setChatId: (chatId) => set({ chatId }),
    characterId: null,
    setCharacterId: (characterId) => set({ characterId }),
}));
