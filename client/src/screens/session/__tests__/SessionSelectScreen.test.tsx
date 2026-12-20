import React from 'react';
import { render, fireEvent, waitFor } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);
jest.mock('react-native-safe-area-context', () => require('react-native-safe-area-context/jest/mock').default);

jest.mock('../../../state/useAuth', () => ({ useAuth: () => ({ status: 'signedIn', logout: jest.fn() }) }));
jest.mock('../../../auth/tokenStore', () => ({
    secureTokenStore: { load: jest.fn().mockResolvedValue({ accessToken: 'tok', refreshToken: 'r', expiresAt: 0 }) },
}));

const mockListSessions = jest.fn().mockResolvedValue([]);
const mockCreateSession = jest.fn().mockResolvedValue({ chatId: 'chat_1' });
jest.mock('../../../net/sessionsClient', () => ({
    listSessions: (...args: unknown[]) => mockListSessions(...args),
    createSession: (...args: unknown[]) => mockCreateSession(...args),
}));

const mockListCases = jest.fn().mockResolvedValue([
    { id: 'harbour', name: 'Гавань', kind: 'adventure', rules: 'threshold', scenario: 'investigation', blurb: 'Дело о контрабанде' },
    { id: 'lighthouse', name: 'Маяк', kind: 'adventure', rules: 'dnd5e', scenario: 'adventure', blurb: 'Приключение у маяка' },
    { id: 'nightguest', name: 'Гость к ночи', kind: 'vignette', rules: 'vignette', scenario: 'vignette', blurb: 'Ночная сцена' },
]);
jest.mock('../../../net/cases', () => ({
    listCases: (...args: unknown[]) => mockListCases(...args),
}));

import { SafeAreaProvider } from 'react-native-safe-area-context';
import { ThemeProvider } from '../../../theme/ThemeContext';
import { SessionSelectScreen, SessionSelectScreenProps } from '../SessionSelectScreen';
import { useCharacters } from '../../../state/characters';

function mount(extra: Partial<SessionSelectScreenProps> = {}) {
    const onPick = extra.onPick ?? jest.fn();
    return render(
        <SafeAreaProvider>
            <ThemeProvider>
                <SessionSelectScreen onPick={onPick} {...extra} />
            </ThemeProvider>
        </SafeAreaProvider>,
    );
}

describe('SessionSelectScreen', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockListSessions.mockResolvedValue([]);
        mockCreateSession.mockResolvedValue({ chatId: 'chat_1' });
        mockListCases.mockResolvedValue([
            { id: 'harbour', name: 'Гавань', rules: 'threshold', scenario: 'investigation', blurb: 'Дело о контрабанде' },
            { id: 'lighthouse', name: 'Маяк', rules: 'dnd5e', scenario: 'adventure', blurb: 'Приключение у маяка' },
        ]);
        useCharacters.setState({
            characters: [
                { id: 'chr_threshold', name: 'Аня', ruleset: 'threshold', archetypeId: 'a.inspector', stats: [], tags: [] },
                { id: 'chr_dnd5e', name: 'Борис', ruleset: 'dnd5e', archetypeId: 'rogue', stats: [], tags: [] },
            ],
        });
    });

    it('renders characters from store', async () => {
        const { getByText } = await mount();
        await waitFor(() => expect(getByText('Аня')).toBeTruthy());
        expect(getByText('Борис')).toBeTruthy();
    });

    it('shows + New Character button even when characters already exist', async () => {
        const onCreateCharacter = jest.fn();
        const { getByText } = await mount({ onCreateCharacter });
        await waitFor(() => expect(getByText('+ New Character')).toBeTruthy());

        await fireEvent.press(getByText('+ New Character'));
        expect(onCreateCharacter).toHaveBeenCalledTimes(1);
    });

    it('auto-selects initialCharacterId and displays compatible adventures', async () => {
        const { getByText, queryByText } = await mount({ initialCharacterId: 'chr_dnd5e' });
        await waitFor(() => expect(getByText('Маяк')).toBeTruthy());
        expect(queryByText('Гавань')).toBeNull();
    });

    it('lists active sessions under CONTINUE and resumes on press', async () => {
        mockListSessions.mockResolvedValue([
            { chatId: 'chat_existing', caseId: 'harbour', seed: 42, createdAt: Math.floor(Date.now() / 1000) - 120 },
        ]);
        const onPick = jest.fn();
        const { getByText } = await mount({ onPick });

        await waitFor(() => expect(getByText('CONTINUE')).toBeTruthy());
        expect(getByText('Гавань')).toBeTruthy();

        await fireEvent.press(getByText('Гавань'));
        expect(onPick).toHaveBeenCalledWith({ chatId: 'chat_existing', kind: 'turn' });
    });

    it('filtering shows only dnd5e-compatible adventures when dnd5e character is picked', async () => {
        const { getByText, queryByText } = await mount();
        await waitFor(() => expect(getByText('Борис')).toBeTruthy());

        await fireEvent.press(getByText('Борис'));

        await waitFor(() => expect(getByText('Маяк')).toBeTruthy());
        expect(queryByText('Гавань')).toBeNull();
    });

    it('Start Session calls createSession(token, caseId, characterId) and onPick', async () => {
        const onPick = jest.fn();
        const { getByText } = await mount({ onPick });
        await waitFor(() => expect(getByText('Аня')).toBeTruthy());

        await fireEvent.press(getByText('Аня'));
        await waitFor(() => expect(getByText('Гавань')).toBeTruthy());
        await fireEvent.press(getByText('Гавань'));
        await fireEvent.press(getByText('Start Session'));

        await waitFor(() => expect(mockCreateSession).toHaveBeenCalledWith('tok', 'harbour', 'chr_threshold'));
        expect(onPick).toHaveBeenCalledWith({ chatId: 'chat_1', kind: 'turn', characterId: 'chr_threshold' });
    });

    it('vignette character sees vignette adventure and onPick gets kind=vignette', async () => {
        mockListCases.mockResolvedValue([
            { id: 'harbour', name: 'Гавань', kind: 'adventure', rules: 'threshold', scenario: 'investigation', blurb: 'Дело о контрабанде' },
            { id: 'lighthouse', name: 'Маяк', kind: 'adventure', rules: 'dnd5e', scenario: 'adventure', blurb: 'Приключение у маяка' },
            { id: 'nightguest', name: 'Гость к ночи', kind: 'vignette', rules: 'vignette', scenario: 'vignette', blurb: 'Ночная сцена' },
        ]);
        useCharacters.setState({
            characters: [
                { id: 'chr_vig', name: 'Тень', ruleset: 'vignette', archetypeId: 'a.witness', stats: [], tags: [] },
            ],
        });
        const onPick = jest.fn();
        const { getByText, queryByText } = await mount({ onPick });
        await waitFor(() => expect(getByText('Тень')).toBeTruthy());

        await fireEvent.press(getByText('Тень'));
        await waitFor(() => expect(getByText('Гость к ночи')).toBeTruthy());
        expect(queryByText('Гавань')).toBeNull();
        expect(queryByText('Маяк')).toBeNull();
        await fireEvent.press(getByText('Гость к ночи'));
        await fireEvent.press(getByText('Start Session'));

        await waitFor(() => expect(mockCreateSession).toHaveBeenCalledWith('tok', 'nightguest', 'chr_vig'));
        expect(onPick).toHaveBeenCalledWith({ chatId: 'chat_1', kind: 'vignette', characterId: 'chr_vig' });
    });
});
