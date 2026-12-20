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
import { PartyScreen } from '../PartyScreen';
import { TurnView, Who } from '../../turnview/types';

function viewWith(participants: Who[]): TurnView {
    return {
        version: 1,
        scene: { node: 'quay', title: 'Пристань' },
        participants,
    };
}

function mount(view: TurnView) {
    return render(
        <SafeAreaProvider>
            <ThemeProvider>
                <PartyScreen view={view} />
            </ThemeProvider>
        </SafeAreaProvider>,
    );
}

const ULE: Who = { id: 'ule', name: 'Уле', disposition: -1 };
const FISHER: Who = { id: 'fisher', name: 'Рыбак', disposition: -1 };
const COMPANION: Who = { id: 'dog', name: 'Пёс', disposition: 1 };

describe('PartyScreen', () => {
    it('shows the companions, not the NPCs of the scene', async () => {
        const { getByText, queryByText } = await mount(viewWith([ULE, FISHER, COMPANION]));

        // Спутник — в партии.
        expect(getByText('Пёс')).toBeTruthy();
        // NPC сцены — не партия: они часть дела, а не отряд.
        expect(queryByText('Уле')).toBeNull();
        expect(queryByText('Рыбак')).toBeNull();
    });

    it('says so when the player travels alone', async () => {
        const { getByText } = await mount(viewWith([ULE, FISHER]));
        expect(getByText('You travel alone for now.')).toBeTruthy();
    });

    it('an empty scene is an empty party, not a crash', async () => {
        const { getByText } = await mount(viewWith([]));
        expect(getByText('You travel alone for now.')).toBeTruthy();
    });
});
