import React from 'react';
import { render, waitFor } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);
jest.mock('expo-font', () => ({
    useFonts: () => [true, null],
}));
jest.mock('react-native-safe-area-context', () => require('react-native-safe-area-context/jest/mock').default);
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { ThemeProvider } from '../../theme/ThemeContext';
import { CharacterScreen } from '../CharacterScreen';
import { useAppStore } from '../../state/store';
import { TurnView } from '../../turnview/types';

jest.mock('../../net/charactersClient', () => ({
    getCharacter: jest.fn(),
}));

jest.mock('../../auth/tokenStore', () => ({
    secureTokenStore: { load: jest.fn(async () => ({ accessToken: 'tok', expiresAt: 0 })) },
}));

import { getCharacter } from '../../net/charactersClient';

const mockGetCharacter = getCharacter as jest.MockedFunction<typeof getCharacter>;

const VIEW: TurnView = {
    version: 1,
    scene: { node: 'quay', title: 'Пристань' },
    meters: [
        { label: 'Здоровье', kind: 'harm', value: 7, max: 12, surface: true },
        { label: 'Запас', kind: 'grit', value: 3, max: 5, surface: true },
        { label: 'Скрытое', kind: 'harm', value: 2, max: 4, surface: false },
    ],
};

function mount(view: TurnView = VIEW) {
    return render(
        <SafeAreaProvider>
            <ThemeProvider>
                <CharacterScreen view={view} />
            </ThemeProvider>
        </SafeAreaProvider>,
    );
}

beforeEach(() => {
    mockGetCharacter.mockReset();
    useAppStore.setState({ characterId: 'chr_1' });
});

describe('CharacterScreen', () => {
    it('shows the hero: name, archetype, traits and the full sheet', async () => {
        mockGetCharacter.mockResolvedValue({
            id: 'chr_1',
            name: 'Трен',
            ruleset: 'dnd5e',
            archetype: 'rogue',
            stats: [{ label: 'Dex', value: 16 }],
            tags: ['sneak', 'armour'],
            sheet: { str: 10, dex: 16, con: 12, max_hp: 9, ac: 13 },
        });

        const { getByText } = await mount();

        await waitFor(() => expect(getByText('Трен')).toBeTruthy());
        expect(getByText('ROGUE')).toBeTruthy();
        expect(getByText('sneak')).toBeTruthy();
        expect(getByText('armour')).toBeTruthy();
        // Лист — целиком: характеристики плиткой, остальное строками.
        expect(getByText('DEX')).toBeTruthy();
        expect(getByText('max_hp')).toBeTruthy();
        expect(getByText('ac')).toBeTruthy();
    });

    it('does not offer scene actions — those belong to the chat', async () => {
        mockGetCharacter.mockResolvedValue({
            id: 'chr_1', name: 'Трен', ruleset: 'dnd5e', archetype: 'rogue', stats: [], tags: [],
        });

        const { queryByText } = await mount();

        await waitFor(() => expect(queryByText('talk to Уле')).toBeNull());
        // Варианты действий приходят из вида — но вкладка про персонажа их не рисует.
        expect(queryByText('talk to Уле')).toBeNull();
    });

    it('shows only the surfaced meters', async () => {
        mockGetCharacter.mockResolvedValue({
            id: 'chr_1', name: 'Трен', ruleset: 'dnd5e', archetype: 'rogue', stats: [], tags: [],
        });

        const { getByText, queryByText } = await mount();

        await waitFor(() => expect(getByText('Здоровье')).toBeTruthy());
        expect(getByText('7/12')).toBeTruthy();
        // Мера со surface=false — не для игрока.
        expect(queryByText('Скрытое')).toBeNull();
    });

    it('says so when the session has no character', async () => {
        useAppStore.setState({ characterId: null });
        const { getByText } = await mount();
        expect(getByText('No character in this session yet.')).toBeTruthy();
        expect(mockGetCharacter).not.toHaveBeenCalled();
    });

    it('reports a failed read instead of showing a blank hero', async () => {
        mockGetCharacter.mockRejectedValue(new Error('no such character'));
        const { getByText } = await mount();
        await waitFor(() => expect(getByText('no such character')).toBeTruthy());
    });
});
