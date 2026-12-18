import React from 'react';
import { StyleSheet } from 'react-native';
import { render, fireEvent } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);

import { Text } from '@genie/ds';
import { ThemeProvider } from '../../../theme/ThemeContext';
import { Feed } from '../Feed';
import { REQUIRED_KEYS, rendererFor } from '../registry';
import { FeedItem } from '../types';

// Лента чата: элементы уходят в реестр по ключу {side, kind}, каждый рендерится
// пузырём с асимметричным хвостом. Инвариант: НИ ОДИН элемент не рисуется вне пузыря.

function mount(items: FeedItem[], onOpenMap?: () => void) {
    return render(
        <ThemeProvider>
            <Feed items={items} onOpenMap={onOpenMap} />
        </ThemeProvider>,
    );
}

test('пустая лента не рисует ничего', async () => {
    const { toJSON } = await mount([]);
    expect(toJSON()).toBeNull();
});

test('реестр закрывает все обязательные ключи {side, kind}', async () => {
    const missing = REQUIRED_KEYS.filter((k) => !rendererFor(k.side, k.kind));
    expect(missing).toEqual([]);
});

test('элемент подбирается рендерером по ключу {side, kind}', async () => {
    // Один и тот же kind на разных сторонах — разные рендереры: NPC-реплика
    // с чипом имени против реплики игрока справа с подписью «ВЫ».
    const { getByText, queryByText } = await mount([
        { side: 'npc', kind: 'npc_line', payload: { text: 'Стражник молчит', speaker: { name: 'Берн' } } },
        { side: 'player', kind: 'player_text', payload: { text: 'Я вхожу в ворота' } },
    ]);
    expect(getByText('БЕРН')).toBeTruthy();
    expect(getByText('Я вхожу в ворота')).toBeTruthy();
    expect(getByText('ВЫ')).toBeTruthy();
    expect(queryByText('МАСТЕР')).toBeNull();
});

test('разделитель сцены рисуется центральной линейкой с подписью', async () => {
    const { getByText } = await mount([
        { side: 'gm', kind: 'scene_divider', payload: { text: 'День 4 · Пещерный шёпот · 03:17' } },
    ]);
    expect(getByText(/День 4 · Пещерный шёпот · 03:17/)).toBeTruthy();
});

test('бросок игрока рисуется карточкой на его стороне с раскладом и порогом', async () => {
    const { getByText } = await mount([
        {
            side: 'player',
            kind: 'player_roll',
            payload: {
                text: 'ВНИМАНИЕ',
                roll: {
                    terms: [{ label: 'внимание', value: 2 }],
                    target: 12,
                    tier: 'success',
                    label: 'успех',
                },
            },
        },
    ]);
    expect(getByText('ВНИМАНИЕ')).toBeTruthy();
    expect(getByText(/внимание \+2/)).toBeTruthy();
    expect(getByText(/ПРОТИВ 12/)).toBeTruthy();
    expect(getByText('УСПЕХ')).toBeTruthy();
});

test('мини-карта рисуется на стороне Мастера и по тапу открывает карту', async () => {
    const onOpenMap = jest.fn();
    const { getByText, getByLabelText } = await mount(
        [{ side: 'gm', kind: 'inline_map', payload: { text: 'Сводчатый зал' } }],
        onOpenMap,
    );
    expect(getByText('КАРТА СЦЕНЫ')).toBeTruthy();
    expect(getByText('Сводчатый зал')).toBeTruthy();
    await fireEvent.press(getByLabelText('Сводчатый зал'));
    expect(onOpenMap).toHaveBeenCalledTimes(1);
});

test('раскрытие рисуется карточкой с портретом и заголовком', async () => {
    const { getByText } = await mount([
        {
            side: 'gm',
            kind: 'reveal',
            payload: {
                text: 'Тот, кто читает шёпот',
                reveal: { kind: 'npc', title: 'Эрлин', subtitle: 'хранительница архива' },
            },
        },
    ]);
    expect(getByText('ОТКРЫТИЕ')).toBeTruthy();
    expect(getByText('Эрлин')).toBeTruthy();
    expect(getByText('хранительница архива')).toBeTruthy();
});

test('раскрытие предмета подписан как НАЙДЕНО', async () => {
    const { getByText } = await mount([
        {
            side: 'gm',
            kind: 'reveal',
            payload: { reveal: { kind: 'item', title: 'Камень шёпота' } },
        },
    ]);
    expect(getByText('НАЙДЕНО')).toBeTruthy();
    expect(getByText('Камень шёпота')).toBeTruthy();
});

test('«печатает» рисует индикатор в пузыре Мастера', async () => {
    const { getByLabelText } = await mount([{ side: 'gm', kind: 'typing', payload: {} }]);
    expect(getByLabelText('Мастер печатает')).toBeTruthy();
});

test('неизвестный ключ рендерится безопасным дефолтом — пузырём Мастера', async () => {
    const { getByText } = await mount([
        { side: 'gm', kind: 'narration', payload: { text: 'Туман ползёт с пристани' } },
    ]);
    expect(getByText(/Туман ползёт с пристани/)).toBeTruthy();
});

test('пустой элемент без текста не рисуется', async () => {
    const { queryAllByTestId } = await mount([{ side: 'gm', kind: 'narration', payload: {} }]);
    // Пузырей в дереве нет — только пустой контейнер ленты.
    expect(queryAllByTestId('feed-bubble')).toHaveLength(0);
});

test('инвариант: каждый элемент ленты рисуется ВНУТРИ пузыря', async () => {
    // Сцена с элементом каждого вида: ни один рендер не должен вылезать наружу пузыря.
    const items: FeedItem[] = [
        { side: 'gm', kind: 'narration', payload: { text: 'Туман ползёт' } },
        { side: 'gm', kind: 'npc_line', payload: { text: 'Страж молчит', speaker: { name: 'Берн' } } },
        { side: 'gm', kind: 'inline_map', payload: { text: 'Сводчатый зал' } },
        { side: 'gm', kind: 'reveal', payload: { reveal: { kind: 'npc', title: 'Эрлин' } } },
        { side: 'gm', kind: 'typing', payload: {} },
        { side: 'npc', kind: 'npc_line', payload: { text: 'Идёшь сюда?', speaker: { name: 'Гар' } } },
        { side: 'player', kind: 'player_text', payload: { text: 'Я иду' } },
        { side: 'player', kind: 'player_roll', payload: { text: 'ВНИМАНИЕ', roll: { target: 12, tier: 'success', label: 'успех' } } },
    ];
    const { getAllByTestId } = await mount(items);
    const bubbles = getAllByTestId('feed-bubble');
    // Восемь элементов — восемь пузырей (разделитель сцены — структурная линейка, не пузырь).
    expect(bubbles).toHaveLength(items.length);
});

test('хвост пузыря асимметричен: у Мастера 4/22/22/22, у игрока 22/22/4/22', async () => {
    const { getAllByTestId } = await mount([
        { side: 'gm', kind: 'narration', payload: { text: 'Туман ползёт' } },
        { side: 'player', kind: 'player_text', payload: { text: 'Я иду' } },
    ]);
    const bubbles = getAllByTestId('feed-bubble');
    const [gm, player] = bubbles;

    // Мастер: хвост сверху слева (4), остальные углы скруглены (22).
    expect(StyleSheet.flatten(gm.props.style)).toEqual(
        expect.objectContaining({
            borderTopLeftRadius: 4,
            borderTopRightRadius: 22,
            borderBottomRightRadius: 22,
            borderBottomLeftRadius: 22,
        }),
    );
    // Игрок: хвост снизу справа (4), остальные углы скруглены (22).
    expect(StyleSheet.flatten(player.props.style)).toEqual(
        expect.objectContaining({
            borderTopLeftRadius: 22,
            borderTopRightRadius: 22,
            borderBottomRightRadius: 4,
            borderBottomLeftRadius: 22,
        }),
    );
});

test('пузырь игрока выровнен вправо, пузырь Мастера — влево', async () => {
    const { getAllByTestId } = await mount([
        { side: 'gm', kind: 'narration', payload: { text: 'Туман ползёт' } },
        { side: 'player', kind: 'player_text', payload: { text: 'Я иду' } },
    ]);
    const [gm, player] = getAllByTestId('feed-bubble');
    expect(StyleSheet.flatten(gm.props.style)).toEqual(expect.objectContaining({ alignSelf: 'flex-start' }));
    expect(StyleSheet.flatten(player.props.style)).toEqual(expect.objectContaining({ alignSelf: 'flex-end' }));
});
