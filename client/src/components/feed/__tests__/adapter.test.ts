import { blocksToFeedItems, turnViewToFeedItems } from '../adapter';
import { Block, TurnView } from '../../../turnview/types';

// Адаптер вида хода → элементы ленты. Протокол не меняется: сервер отдаёт блоки
// прозы, адаптер раскладывает их в элементы с ключом {side, kind}.

test('блок Мастера становится прозой на стороне gm', () => {
    const items = blocksToFeedItems([{ kind: 'gm', text: 'Туман ползёт' }]);
    expect(items).toHaveLength(1);
    expect(items[0].side).toBe('gm');
    expect(items[0].kind).toBe('narration');
    expect(items[0].payload.text).toBe('Туман ползёт');
});

test('блок NPC становится репликой npc с подписью имени', () => {
    const items = blocksToFeedItems([
        { kind: 'npc', text: 'Страж молчит', speaker: { id: 'n1', name: 'Берн', disposition: 0 } },
    ]);
    expect(items[0].side).toBe('npc');
    expect(items[0].kind).toBe('npc_line');
    expect(items[0].payload.speaker?.name).toBe('Берн');
});

test('блок игрока становится репликой на его стороне', () => {
    const items = blocksToFeedItems([{ kind: 'player', text: 'Я вхожу в ворота' }]);
    expect(items[0].side).toBe('player');
    expect(items[0].kind).toBe('player_text');
});

test('исход броска становится карточкой броска на стороне игрока', () => {
    const block = {
        kind: 'resolution',
        text: 'ВНИМАНИЕ',
        resolution: {
            target: 12,
            margin: 1,
            outcome: { label: 'успех', tier: 'success' },
            terms: [{ label: 'внимание', value: 2 }],
        },
    } as unknown as Block;
    const items = blocksToFeedItems([block]);
    expect(items[0].side).toBe('player');
    expect(items[0].kind).toBe('player_roll');
    expect(items[0].payload.roll?.target).toBe(12);
    expect(items[0].payload.roll?.tier).toBe('success');
    expect(items[0].payload.roll?.terms).toEqual([{ label: 'внимание', value: 2 }]);
});

test('неизвестный вид блока трактуется как проза Мастера', () => {
    const items = blocksToFeedItems([{ kind: 'что-то-новое', text: 'текст' }]);
    expect(items[0].side).toBe('gm');
    expect(items[0].kind).toBe('narration');
});

test('бросок NPC становится карточкой броска на стороне npc', () => {
    const block = {
        kind: 'npc_resolution',
        text: 'ВНИМАНИЕ',
        resolution: {
            target: 15,
            margin: -2,
            outcome: { label: 'провал', tier: 'fail' },
            terms: [{ label: 'мастерство', value: 4 }],
        },
    } as unknown as Block;
    const items = blocksToFeedItems([block]);
    expect(items[0].side).toBe('npc');
    expect(items[0].kind).toBe('player_roll');
    expect(items[0].payload.roll?.target).toBe(15);
    expect(items[0].payload.roll?.tier).toBe('fail');
});

test('пустой список блоков даёт пустую ленту', () => {
    expect(blocksToFeedItems(undefined)).toEqual([]);
    expect(blocksToFeedItems([])).toEqual([]);
});

test('вид хода начинается с разделителя сцены', () => {
    const view: TurnView = {
        version: 1,
        scene: { node: 'n_quay', title: 'Пристань' },
        narration: [{ kind: 'gm', text: 'Причал тонет в тумане' }],
    };
    const items = turnViewToFeedItems(view);
    expect(items[0].kind).toBe('scene_divider');
    expect(items[0].payload.text).toBe('Пристань');
    expect(items[1].kind).toBe('narration');
});

test('разделитель сервера не дублируется с разделителем сцены', () => {
    const view: TurnView = {
        version: 1,
        scene: { node: 'n_quay', title: 'Пристань' },
        narration: [
            { kind: 'scene_divider', text: 'День 4 · 03:17' },
            { kind: 'gm', text: 'Причал тонет в тумане' },
        ],
    };
    const items = turnViewToFeedItems(view);
    const dividers = items.filter((i) => i.kind === 'scene_divider');
    expect(dividers).toHaveLength(1);
    expect(dividers[0].payload.text).toBe('День 4 · 03:17');
});

test('streaming-блок сохраняет флаг стриминга', () => {
    const items = blocksToFeedItems([{ kind: 'gm', text: 'Туман', streaming: true }]);
    expect(items[0].payload.streaming).toBe(true);
});
