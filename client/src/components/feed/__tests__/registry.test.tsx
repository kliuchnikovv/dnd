import React from 'react';
import { render } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);

import { Text } from 'react-native';
import { ThemeProvider } from '../../../theme/ThemeContext';
import { Feed } from '../Feed';
import { registerRenderer, registeredKeys, rendererFor } from '../registry';
import { FeedItem } from '../types';

// Реестр рендереров ленты: слот {side, kind} можно переопределить, не трогая
// остальной код. Это то, что делает ленту «pluggable».

function mount(items: FeedItem[]) {
    return render(
        <ThemeProvider>
            <Feed items={items} />
        </ThemeProvider>,
    );
}

test('в реестре есть слот под каждый заявленный ключ', async () => {
    const keys = registeredKeys();
    expect(keys).toEqual(expect.arrayContaining(['gm:narration', 'npc:npc_line', 'player:player_roll']));
});

test('рендерер под ключом находится по паре {side, kind}', async () => {
    expect(rendererFor('gm', 'narration')).toBeDefined();
    expect(rendererFor('player', 'player_roll')).toBeDefined();
    // Тот же kind на другой стороне — другой слот.
    expect(rendererFor('npc', 'narration')).toBeDefined();
    expect(rendererFor('player', 'narration')).toBeUndefined();
});

test('переопределение слота меняет рендер, отмена — возвращает прежний', async () => {
    const restore = registerRenderer('gm', 'narration', ({ item }) => (
        <Text>{`[переопределено] ${item.payload.text}`}</Text>
    ));

    const first = await mount([{ side: 'gm', kind: 'narration', payload: { text: 'Туман' } }]);
    expect(first.getByText('[переопределено] Туман')).toBeTruthy();

    restore();

    const second = await mount([{ side: 'gm', kind: 'narration', payload: { text: 'Туман' } }]);
    expect(second.queryByText('[переопределено] Туман')).toBeNull();
    expect(second.getByText('Туман')).toBeTruthy();
});

test('переопределение одного слота не трогает соседние', async () => {
    const restore = registerRenderer('gm', 'narration', ({ item }) => (
        <Text>{`[свой] ${item.payload.text}`}</Text>
    ));

    const { getByText } = await mount([
        { side: 'gm', kind: 'narration', payload: { text: 'Туман' } },
        { side: 'player', kind: 'player_text', payload: { text: 'Я иду' } },
    ]);
    expect(getByText('[свой] Туман')).toBeTruthy();
    expect(getByText('Я иду')).toBeTruthy();

    restore();
});
