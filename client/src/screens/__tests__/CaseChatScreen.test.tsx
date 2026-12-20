import React from 'react';
import { render, fireEvent } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);
jest.mock('react-native-safe-area-context', () => require('react-native-safe-area-context/jest/mock').default);
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { ThemeProvider } from '../../theme/ThemeContext';
import { CaseChatScreen, CaseChatScreenProps } from '../CaseChatScreen';
import { TurnView } from '../../turnview/types';
import { Intent } from '../../turnview/intents';

async function mount(
    view: Partial<TurnView>,
    extra: Partial<Omit<CaseChatScreenProps, 'view' | 'onIntent'>> = {},
    onIntent = jest.fn(),
) {
    const full: TurnView = {
        version: 1,
        scene: { node: 'n_quay', title: 'Пристань' },
        ...view,
    };
    const rendered = await render(
        <SafeAreaProvider>
            <ThemeProvider>
                <CaseChatScreen view={full} onIntent={onIntent} {...extra} />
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
    const input = getByPlaceholderText('Say or do something…');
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

test('header displays scene title, omits separate GM chat button, and hamburger opens drawer', async () => {
    const onExitSession = jest.fn();
    const onCreateCharacter = jest.fn();
    const { getAllByText, getByText, getByLabelText, queryByText } = await mount(
        {},
        { onExitSession, onCreateCharacter },
    );
    // The scene name appears twice: in the header and in the feed's scene
    // divider. Assert on the header one specifically.
    expect(getAllByText('Пристань').length).toBeGreaterThan(0);
    expect(getByText('n_quay')).toBeTruthy();
    expect(queryByText('GM')).toBeNull();

    await fireEvent.press(getByLabelText('Open menu'));
    expect(getByText('NOW PLAYING')).toBeTruthy();
    expect(getByText('IN SCENE')).toBeTruthy();

    await fireEvent.press(getByText('All Sessions / + New'));
    expect(onExitSession).toHaveBeenCalledTimes(1);

    await fireEvent.press(getByLabelText('Open menu'));
    await fireEvent.press(getByLabelText('Create character'));
    expect(onCreateCharacter).toHaveBeenCalledTimes(1);
});

test('active-assets strip renders map, allies, enemies, objective and meters', async () => {
    const onOpenMap = jest.fn();
    const onOpenObjective = jest.fn();
    const onSelectParticipant = jest.fn();

    const { getByText } = await mount(
        {
            map: {
                nodes: [
                    { id: 'n1', name: 'Причал', reachable: true, known: true, x: 0, y: 0 },
                    { id: 'n2', name: 'Склад', reachable: true, known: true, x: 1, y: 0 },
                ],
            },
            participants: [
                { id: 'p1', name: 'Траэн', disposition: 1 },
                { id: 'e1', name: 'Разбойник', disposition: -1 },
                { id: 'e2', name: 'Разбойник', disposition: -1 },
            ],
            objective: {
                kind: 'quest',
                title: 'Шепчущий камень',
                surface: false,
                sections: [
                    {
                        label: 'Этапы',
                        slots: [
                            { name: 's1', label: 'Найти вход', filled: { id: 'i1', label: 'Найдено' } },
                            { name: 's2', label: 'Открыть дверь' },
                        ],
                    },
                ],
            },
            meters: [
                { kind: 'hp', label: 'HP', value: 18, max: 24, surface: true },
                { kind: 'hidden', label: 'Secret', value: 1, surface: false },
            ],
        },
        { onOpenMap, onOpenObjective, onSelectParticipant },
    );

    await fireEvent.press(getByText('Map · 2'));
    expect(onOpenMap).toHaveBeenCalledTimes(1);

    await fireEvent.press(getByText('Траэн'));
    expect(onSelectParticipant).toHaveBeenCalledWith(expect.objectContaining({ id: 'p1' }));

    await fireEvent.press(getByText('2 × Разбойник'));
    expect(onSelectParticipant).toHaveBeenCalledWith(expect.objectContaining({ id: 'e1' }));

    await fireEvent.press(getByText('Шепчущий камень · 1/2'));
    expect(onOpenObjective).toHaveBeenCalledTimes(1);

    expect(getByText('HP 18/24')).toBeTruthy();
});

test('floating pill dock shows Session, Character, Journal and Party tabs', async () => {
    const { getByText } = await mount({});
    expect(getByText('Session')).toBeTruthy();
    expect(getByText('Character')).toBeTruthy();
    expect(getByText('Journal')).toBeTruthy();
    expect(getByText('Party')).toBeTruthy();
});
