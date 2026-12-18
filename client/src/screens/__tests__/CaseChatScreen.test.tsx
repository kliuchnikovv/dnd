import React from 'react';
import { render, fireEvent } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);
// react-native-safe-area-context в jsdom-окружении без реального layout не
// резолвит insets и держит дерево пустым (см. пакетный jest/mock.tsx) —
// подменяем на него, чтобы useSafeAreaInsets() внутри экрана сразу отдавал нули.
jest.mock('react-native-safe-area-context', () => require('react-native-safe-area-context/jest/mock').default);
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { ThemeProvider } from '../../theme/ThemeContext';
import { CaseChatScreen } from '../CaseChatScreen';
import { TurnView } from '../../turnview/types';
import { Intent } from '../../turnview/intents';

// CaseChatScreen — весь разговор с делом как чат: лента прозы, чипы вариантов
// и поле свободного ввода. Заголовка сцены нет — описание места приходит
// прозой Мастера.
async function mount(view: Partial<TurnView>, onIntent = jest.fn()) {
    const full: TurnView = {
        version: 1,
        scene: { node: 'n_quay', title: 'Пристань' },
        ...view,
    };
    const rendered = await render(
        <SafeAreaProvider>
            <ThemeProvider>
                <CaseChatScreen view={full} onIntent={onIntent} />
            </ThemeProvider>
        </SafeAreaProvider>,
    );
    return { onIntent, ...rendered };
}

test('лента рисует прозу Мастера и реплику NPC одним потоком', async () => {
    const { getByText } = await mount({
        narration: [
            { kind: 'gm', text: 'Причал тонет в тумане' },
            { kind: 'npc', text: 'Стражник молчит', speaker: { id: 'npc1', name: 'Берн', disposition: 0 } },
        ],
    });
    expect(getByText(/Причал тонет в тумане/)).toBeTruthy();
    expect(getByText(/Стражник молчит/)).toBeTruthy();
    // Имя говорящего подписано — видно, кто сказал реплику.
    expect(getByText('БЕРН')).toBeTruthy();
});

test('варианты-чипы отправляют интент по токену', async () => {
    const { getByText, onIntent } = await mount({
        options: [
            { id: 'o1', label: 'Осмотреть пристань', token: 'tok-1' },
            { id: 'o2', label: 'Спросить Берна', token: 'tok-2', reply: true },
        ],
    });
    await fireEvent.press(getByText('Осмотреть пристань'));
    expect(onIntent).toHaveBeenCalledTimes(1);
    const intent = onIntent.mock.calls[0][0] as Intent;
    expect(intent.kind).toBe('token');
});

test('свободный ввод отправляет free-интент', async () => {
    const { getByPlaceholderText, onIntent } = await mount({});
    const input = getByPlaceholderText('сказать или сделать…');
    await fireEvent.changeText(input, 'где выход?');
    await fireEvent(input, 'submitEditing');
    expect(onIntent).toHaveBeenCalledTimes(1);
    const intent = onIntent.mock.calls[0][0] as Intent;
    expect(intent.kind).toBe('free');
    if (intent.kind === 'free') {
        expect(intent.text).toBe('где выход?');
    }
});

test('пустая лента и пустые варианты не роняют экран', async () => {
    const { queryByText } = await mount({});
    expect(queryByText(/Причал тонет/)).toBeNull();
});

test('лента экрана рисует элементы пузырями через реестр', async () => {
    const { getAllByTestId, getByText } = await mount({
        narration: [
            { kind: 'gm', text: 'Причал тонет в тумане' },
            { kind: 'npc', text: 'Стражник молчит', speaker: { id: 'npc1', name: 'Берн', disposition: 0 } },
            { kind: 'player', text: 'Я вхожу в ворота' },
        ],
    });
    // Разделитель сцены — линейка, не пузырь; три сообщения — три пузыря.
    expect(getAllByTestId('feed-bubble')).toHaveLength(3);
    expect(getByText(/Причал тонет в тумане/)).toBeTruthy();
    expect(getByText('БЕРН')).toBeTruthy();
    expect(getByText('Я вхожу в ворота')).toBeTruthy();
});

test('мини-карта в ленте открывает карту по тапу', async () => {
    const onOpenMap = jest.fn();
    const view: TurnView = {
        version: 1,
        scene: { node: 'n_quay', title: 'Пристань' },
        narration: [{ kind: 'inline_map', text: 'Сводчатый зал' }],
    };
    const { getByLabelText } = await render(
        <SafeAreaProvider>
            <ThemeProvider>
                <CaseChatScreen view={view} onIntent={jest.fn()} onOpenMap={onOpenMap} />
            </ThemeProvider>
        </SafeAreaProvider>,
    );
    await fireEvent.press(getByLabelText('Сводчатый зал'));
    expect(onOpenMap).toHaveBeenCalledTimes(1);
});
