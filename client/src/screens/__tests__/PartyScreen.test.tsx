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

jest.mock('../../net/charactersClient', () => ({
    getCharacter: jest.fn(),
}));
jest.mock('../../auth/tokenStore', () => ({
    secureTokenStore: { load: jest.fn(async () => ({ accessToken: 'tok', expiresAt: 0 })) },
}));

import { ThemeProvider } from '../../theme/ThemeContext';
import { PartyScreen } from '../PartyScreen';
import { useAppStore } from '../../state/store';
import { getCharacter } from '../../net/charactersClient';
import { TurnView, Who } from '../../turnview/types';

const mockGetCharacter = getCharacter as jest.MockedFunction<typeof getCharacter>;

function viewWith(participants: Who[]): TurnView {
    return {
        version: 1,
        scene: { node: 'quay', title: 'Пристань' },
        participants,
    };
}

const ULE: Who = { id: 'ule', name: 'Уле', disposition: 0 };
const FISHER: Who = { id: 'fisher', name: 'Рыбак', disposition: 0 };
const NIL: Who = { id: 'nils', name: 'Нильс', disposition: 1 };

async function mount(view: TurnView = viewWith([])) {
    return render(
        <SafeAreaProvider>
            <ThemeProvider>
                <PartyScreen view={view} />
            </ThemeProvider>
        </SafeAreaProvider>,
    );
}

beforeEach(() => {
    mockGetCharacter.mockReset();
    useAppStore.setState({ characterId: 'chr_1' });
});

describe('PartyScreen', () => {
    it('shows the hero — a party of one', async () => {
        mockGetCharacter.mockResolvedValue({
            id: 'chr_1', name: 'Трен', ruleset: 'dnd5e', archetype: 'rogue', stats: [], tags: [],
        });

        const { getByText } = await mount();

        await waitFor(() => expect(getByText('Трен')).toBeTruthy());
        expect(getByText('HERO')).toBeTruthy();
    });

    it('does not show the NPCs of the scene', async () => {
        mockGetCharacter.mockResolvedValue({
            id: 'chr_1', name: 'Трен', ruleset: 'dnd5e', archetype: 'rogue', stats: [], tags: [],
        });

        const { getByText, queryByText } = await mount(viewWith([ULE, FISHER, NIL]));

        await waitFor(() => expect(getByText('Трен')).toBeTruthy());
        // NPC сцены — часть дела, а не партия: даже при disposition 0.
        expect(queryByText('Уле')).toBeNull();
        expect(queryByText('Рыбак')).toBeNull();
        // Симпатия к NPC — не партийность: Нильс (disposition 1) тоже не спутник.
        expect(queryByText('Нильс')).toBeNull();
    });

    it('says the player travels alone when there are no companions', async () => {
        mockGetCharacter.mockResolvedValue({
            id: 'chr_1', name: 'Трен', ruleset: 'dnd5e', archetype: 'rogue', stats: [], tags: [],
        });

        const { getByText } = await mount();

        await waitFor(() => expect(getByText('You travel alone for now.')).toBeTruthy());
    });

    it('says so when the session has no character', async () => {
        useAppStore.setState({ characterId: null });
        const { getByText } = await mount();
        expect(getByText('No character in this session yet.')).toBeTruthy();
        expect(mockGetCharacter).not.toHaveBeenCalled();
    });
});
