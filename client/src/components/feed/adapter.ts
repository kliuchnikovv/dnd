import { Block, Resolution, TurnView } from '../../turnview/types';
import { FeedItem, FeedKind, FeedSide } from './types';

// Адаптер: вид хода (TurnView) → элементы ленты (FeedItem[]).
//
// Протокол не меняется: сервер отдаёт блоки прозы, адаптер раскладывает их в элементы
// ленты с ключом {side, kind}. Так лента остаётся единственной точкой расширения:
// новый вид сервера добавляется здесь, а не в рендерере.
//
// Маппинг блоков:
//   gm              → {gm, narration}
//   npc             → {npc, npc_line}   (подпись имени — из block.speaker)
//   player          → {player, player_text}
//   resolution      → {player, player_roll} (карточка броска на стороне игрока)
//   npc_resolution  → {npc, player_roll}   (бросок NPC — на его стороне)
//   system          → {system, scene_divider} (тихая ремарка/линейка)
//   scene_divider   → {gm, scene_divider}
//   inline_map      → {gm, inline_map}
//   reveal          → {gm, reveal}
//   typing          → {gm, typing}
//
// Неизвестный вид блока трактуется как проза Мастера — безопасный дефолт.

/** Вид блока → сторона и содержание элемента ленты. */
const BLOCK_MAP: Record<string, { side: FeedSide; kind: FeedKind }> = {
    gm: { side: 'gm', kind: 'narration' },
    narration: { side: 'gm', kind: 'narration' },
    npc: { side: 'npc', kind: 'npc_line' },
    player: { side: 'player', kind: 'player_text' },
    resolution: { side: 'player', kind: 'player_roll' },
    npc_resolution: { side: 'npc', kind: 'player_roll' },
    system: { side: 'system', kind: 'scene_divider' },
    scene_divider: { side: 'gm', kind: 'scene_divider' },
    inline_map: { side: 'gm', kind: 'inline_map' },
    reveal: { side: 'gm', kind: 'reveal' },
    typing: { side: 'gm', kind: 'typing' },
};

/** Блок хода → элемент ленты. */
export const blockToFeedItem = (block: Block, index = 0): FeedItem => {
    const mapped = BLOCK_MAP[block.kind] ?? { side: 'gm' as FeedSide, kind: 'narration' as FeedKind };

    const item: FeedItem = {
        id: `${mapped.side}:${mapped.kind}:${index}`,
        side: mapped.side,
        kind: mapped.kind,
        payload: {
            text: block.text,
            streaming: block.streaming,
        },
    };

    if (block.speaker) {
        item.payload.speaker = {
            id: block.speaker.id,
            name: block.speaker.name,
            avatar_ref: block.speaker.avatar_ref,
        };
    }

    // Бросок: блок несёт вложенный Resolution (термы, порог, запас, исход).
    if (mapped.kind === 'player_roll') {
        const res = (block as { resolution?: Resolution }).resolution;
        if (res) {
            item.payload.roll = {
                terms: res.terms?.map((t) => ({ label: t.label, value: t.value })),
                target: res.target,
                margin: res.margin,
                tier: res.outcome?.tier,
                label: res.outcome?.label,
            };
        }
        // Подпись карточки — заголовок проверки, если блок его принёс.
        item.payload.text = block.text || item.payload.roll?.label || undefined;
    }

    return item;
};

/** Блоки хода → элементы ленты. */
export const blocksToFeedItems = (blocks?: Block[]): FeedItem[] =>
    (blocks ?? []).map((b, i) => blockToFeedItem(b, i));

/**
 * Вид хода → элементы ленты. Разделитель сцены ставится первым, если у сцены
 * есть заголовок — так лента начинается с «где мы».
 */
export const turnViewToFeedItems = (view: TurnView): FeedItem[] => {
    const items = blocksToFeedItems(view.narration);
    if (!view.scene?.title) return items;

    const divider: FeedItem = {
        id: 'scene_divider:0',
        side: 'gm',
        kind: 'scene_divider',
        payload: { text: view.scene.title },
    };
    // Разделитель не дублируется, если сервер уже прислал свой.
    const hasOwn = items.some((i) => i.kind === 'scene_divider');
    return hasOwn ? items : [divider, ...items];
};
