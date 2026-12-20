import React from 'react';
import { render } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);

import { ThemeProvider } from '../../../theme/ThemeContext';
import { NarrationFeed } from '../NarrationFeed';
import { Block } from '../../../turnview/types';

function mount(narration: Block[]) {
    return render(
        <ThemeProvider>
            <NarrationFeed narration={narration} />
        </ThemeProvider>,
    );
}

test('пустой streaming-блок рисует лоадер «GM is typing», не текст', async () => {
    const { getByLabelText } = await mount([{ kind: 'gm', text: '', streaming: true }]);
    expect(getByLabelText('GM is typing')).toBeTruthy();
});

test('streaming-блок с текстом рисует прозу, а не лоадер', async () => {
    const { getByText, queryByLabelText } = await mount([{ kind: 'gm', text: 'Причал в тумане', streaming: true }]);
    expect(getByText(/Причал в тумане/)).toBeTruthy();
    expect(queryByLabelText('GM is typing')).toBeNull();
});

test('resolution-блок рисует карточку броска инлайн в ленте', async () => {
    const { getByText } = await mount([
        { kind: 'player', text: 'осмотреть журнал' },
        { kind: 'resolution', text: '', resolution: { target: 12, margin: 1, outcome: { label: 'провал', tier: 'fail' }, terms: [{ label: 'внимание', value: 2 }] } } as unknown as Block,
        { kind: 'gm', text: 'В журнале не хватает страницы' },
    ]);
    expect(getByText(/VS 12/)).toBeTruthy();
    expect(getByText(/не хватает страницы/)).toBeTruthy();
});

test('player-блок рисует эхо действия под подписью YOU', async () => {
    const { getByText } = await mount([
        { kind: 'player', text: 'осмотреть журнал' },
        { kind: 'gm', text: 'В журнале не хватает страницы' },
    ]);
    expect(getByText('YOU')).toBeTruthy();
    expect(getByText('осмотреть журнал')).toBeTruthy();
    expect(getByText(/не хватает страницы/)).toBeTruthy();
});
