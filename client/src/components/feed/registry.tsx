import React from 'react';

import { NarrationBubble, NpcLineBubble, PlayerTextBubble } from './bubbles';
import { InlineMapBubble, PlayerRollBubble, RevealBubble, SceneDivider, TypingBubble } from './specials';
import { FeedItem, FeedKey, FeedKind, FeedSide, feedKeyOf } from './types';

// Реестр рендереров ленты: ключ {side, kind} → компонент.
//
// Почему ключ составной: сторона задаёт ГЕОМЕТРИЮ (хвост, выравнивание, заливка),
// kind — СОДЕРЖАНИЕ. Один kind на двух сторонах — разные вещи: «player_roll» на стороне
// игрока — компактная карточка справа, на стороне Мастера — та же карточка слева.
//
// Реестр открытый: слот можно переопределить (registerRenderer), не трогая остальной код.
// Это и есть «pluggable components keyed by {side, kind}» из ТЗ.

// Общие пропсы рендерера: данные элемента + колбэки, которые рендерер может использовать.
export interface FeedRendererProps {
    item: FeedItem;
    /** Тап по мини-карте — открыть экран карты. */
    onOpenMap?: () => void;
    /** Подпись голоса для рендереров, которые её печатают (например, «МАСТЕР»). */
    label?: string;
}

export type FeedRenderer = React.FC<FeedRendererProps>;

const registry = new Map<string, FeedRenderer>();

/** Ключ реестра из пары {side, kind}. */
const key = (side: FeedSide, kind: FeedKind): string => feedKeyOf(side, kind);

/**
 * Регистрирует рендерер под ключом {side, kind}. Переопределяет существующий.
 * Возвращает функцию отмены регистрации (восстанавливает прежний рендерер).
 */
export function registerRenderer(
    side: FeedSide,
    kind: FeedKind,
    renderer: FeedRenderer,
): () => void {
    const k = key(side, kind);
    const previous = registry.get(k);
    registry.set(k, renderer);
    return () => {
        if (previous) registry.set(k, previous);
        else registry.delete(k);
    };
}

/** Рендерер под ключом {side, kind}, если он есть. */
export const rendererFor = (side: FeedSide, kind: FeedKind): FeedRenderer | undefined =>
    registry.get(key(side, kind));

/** Все зарегистрированные ключи — для диагностики и тестов. */
export const registeredKeys = (): string[] => Array.from(registry.keys()).sort();

// Базовые слоты. Порядок регистрации не важен — выбор по ключу.

// --- Сторона Мастера ---
registerRenderer('gm', 'scene_divider', ({ item }) => <SceneDivider payload={item.payload} />);
registerRenderer('gm', 'narration', ({ item, label }) => <NarrationBubble payload={item.payload} label={label} />);
registerRenderer('gm', 'reveal', ({ item }) => <RevealBubble payload={item.payload} />);
registerRenderer('gm', 'inline_map', ({ item, onOpenMap }) => (
    <InlineMapBubble payload={item.payload} onPress={onOpenMap} />
));
registerRenderer('gm', 'typing', ({ label }) => <TypingBubble label={label} />);

// --- Сторона NPC ---
registerRenderer('npc', 'npc_line', ({ item }) => <NpcLineBubble payload={item.payload} />);
registerRenderer('npc', 'narration', ({ item, label }) => <NarrationBubble payload={item.payload} label={label} />);
registerRenderer('npc', 'typing', ({ label }) => <TypingBubble label={label} />);
// NPC может бросать кубики — та же карточка, но на стороне NPC.
registerRenderer('npc', 'player_roll', ({ item }) => <PlayerRollBubble payload={item.payload} />);
registerRenderer('npc', 'reveal', ({ item }) => <RevealBubble payload={item.payload} />);

// --- Сторона игрока ---
registerRenderer('player', 'player_text', ({ item }) => <PlayerTextBubble payload={item.payload} />);
registerRenderer('player', 'player_roll', ({ item }) => <PlayerRollBubble payload={item.payload} />);
registerRenderer('player', 'typing', ({ label }) => <TypingBubble label={label} />);

// --- Сторона системы ---
registerRenderer('system', 'scene_divider', ({ item }) => <SceneDivider payload={item.payload} />);

// Слот по умолчанию для вида, который сервер отдаёт без явной стороны: проза Мастера.
registerRenderer('gm', 'npc_line', ({ item }) => <NpcLineBubble payload={item.payload} />);

/**
 * Рендерит элемент ленты по его ключу {side, kind}.
 * Неизвестный ключ — безопасный дефолт: пузырь Мастера с текстом (как в NarrationFeed).
 * Пустой элемент (нет ни текста, ни данных) не рисуется вовсе.
 *
 * Рендерер вызывается как КОМПОНЕНТ, а не как функция: иначе теряются хуки
 * (useState/useEffect внутри кастомного рендерера).
 */
export const FeedItemView: React.FC<{ item: FeedItem; onOpenMap?: () => void; label?: string }> = ({
    item,
    onOpenMap,
    label,
}) => {
    const renderer = rendererFor(item.side, item.kind);
    if (!renderer) {
        return <FallbackRenderer item={item} label={label} />;
    }
    const Renderer = renderer;
    return <Renderer item={item} onOpenMap={onOpenMap} label={label} />;
};

/**
 * Дефолт для неизвестного ключа: пузырь Мастера с текстом. Ничего не рендерится
 * «вне пузыря» — инвариант ленты держится даже если сервер пришлёт новый kind.
 */
const FallbackRenderer: React.FC<{ item: FeedItem; label?: string }> = ({ item, label }) => {
    const text = item.payload.text;
    if (!text || text.trim() === '') return null;
    return <NarrationBubble payload={item.payload} label={label} />;
};

/** Список ключей, для которых реестр обязан иметь рендерер. */
export const REQUIRED_KEYS: FeedKey[] = [
    { side: 'gm', kind: 'scene_divider' },
    { side: 'gm', kind: 'narration' },
    { side: 'gm', kind: 'npc_line' },
    { side: 'gm', kind: 'inline_map' },
    { side: 'gm', kind: 'reveal' },
    { side: 'gm', kind: 'typing' },
    { side: 'npc', kind: 'npc_line' },
    { side: 'npc', kind: 'player_roll' },
    { side: 'npc', kind: 'reveal' },
    { side: 'player', kind: 'player_text' },
    { side: 'player', kind: 'player_roll' },
    { side: 'system', kind: 'scene_divider' },
];
