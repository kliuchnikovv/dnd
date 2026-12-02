// App-level мок-модели для экранов оболочки (Хаб, Лента Мира, Создание персонажа).
// У них ПОКА НЕТ серверного контракта (в отличие от turn-view) — это локальные view-модели,
// плейсхолдеры до соответствующих серверных спек. Держим их отдельно от turnview/types.ts,
// чтобы не путать с боевым контрактом.

// ── Хаб ────────────────────────────────────────────────────────────────────────
export interface HubModel {
    heroName: string;
    heroReputation: string;
    priority: {
        caseTitle: string;
        line: string;
        cta: string;
    };
    worldDigest: { id: string; text: string; role: 'wound' | 'moss' | 'faint' }[];
}

export const havenHub: HubModel = {
    heroName: 'Дознаватель',
    heroReputation: 'на хорошем счету у магистрата',
    priority: {
        caseTitle: 'Гавань · «Три Кита»',
        line: 'Берн ответил на ваше предписание, пока вас не было. Мастер ждёт вашего хода.',
        cta: 'сделать ход',
    },
    worldDigest: [
        { id: 'w1', text: 'В Нижнем порту сорвана печать с таможенного склада', role: 'wound' },
        { id: 'w2', text: 'Странники подтвердили пропажу «Соляной звезды»', role: 'moss' },
        { id: 'w3', text: 'Магистрат объявил награду за сведения о верфи', role: 'faint' },
    ],
};

// ── Лента Мира ───────────────────────────────────────────────────────────────
export interface WorldEvent {
    id: string;
    kind: 'ambient' | 'hook';
    icon: string; // ключ иконки
    text: string;
    meta: string; // «регион · когда»
    // Только у хука: действие ведёт к интенту/делу.
    action?: { label: string; token: string };
}

export const havenWorldFeed: WorldEvent[] = [
    {
        id: 'e1',
        kind: 'hook',
        icon: 'scale',
        text: 'Магистрат вынес вердикт по делу «Соляной звезды» — виновным назван корабельщик Гест. Кто-то в порту знает, что это ложь.',
        meta: 'Гавань · только что',
        action: { label: 'взять на опровержение', token: 'world_refute_gest' },
    },
    {
        id: 'e2',
        kind: 'ambient',
        icon: 'fire',
        text: 'Странники сожгли брошенный пакгауз у третьего причала, чтобы выкурить крыс.',
        meta: 'Гавань · вчера',
    },
    {
        id: 'e3',
        kind: 'ambient',
        icon: 'anchor',
        text: 'Прилив поднялся выше отметки — нижние мостки затоплены до утра.',
        meta: 'Гавань · этой ночью',
    },
];

// ── Создание персонажа (ruleset-driven: правило «Порог») ──────────────────────
// The archetype catalogue lives with the ruleset on the server
// (GET /rulesets/{kind}/archetypes). It used to be kept here as a mock
// fixture — and a copy of a catalogue is a catalogue that drifts: the list of
// archetypes and the sheet that comes out of them are one and the same
// knowledge, and the two must not disagree.
//
// The hub and the world feed below are still mock fixtures: they are app-level
// view models with no server contract yet.
