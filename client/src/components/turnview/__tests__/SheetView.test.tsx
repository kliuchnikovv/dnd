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

import { ThemeProvider } from '../../../theme/ThemeContext';
import { SheetView } from '../SheetView';

async function mount(sheet: unknown) {
    return render(
        <SafeAreaProvider>
            <ThemeProvider>
                <SheetView sheet={sheet} />
            </ThemeProvider>
        </SafeAreaProvider>,
    );
}

// The fivee sheet: ability scores, proficiency, saves, skills, HP, AC, speed
// and weapons. The client draws what the rule sent, by the rule's own names.
const FIVEE_SHEET = {
    str: 10, dex: 16, con: 12, int: 12, wis: 10, cha: 8, prof: 3,
    skills: ['stealth', 'sleight of hand', 'perception'],
    saves: ['dex', 'int'],
    max_hp: 9, ac: 13, speed: 30,
    weapons: [{ name: 'dagger', reach: 'melee', attack: 'dex', damage: '1d4+dex' }],
};

describe('SheetView', () => {
    it('draws the six ability scores as tiles', async () => {
        const { getByText } = await mount(FIVEE_SHEET);

        await waitFor(() => expect(getByText('STR')).toBeTruthy());
        expect(getByText('DEX')).toBeTruthy();
        expect(getByText('CON')).toBeTruthy();
        expect(getByText('CHA')).toBeTruthy();
        // Значения приходят из листа, а не из словаря клиента.
        expect(getByText('16')).toBeTruthy();
    });

    it('keeps the rest of the sheet: saves, skills, HP, AC, speed, weapons', async () => {
        const { getByText } = await mount(FIVEE_SHEET);

        await waitFor(() => expect(getByText('SHEET')).toBeTruthy());
        expect(getByText('prof')).toBeTruthy();
        expect(getByText('max_hp')).toBeTruthy();
        expect(getByText('ac')).toBeTruthy();
        expect(getByText('speed')).toBeTruthy();
        expect(getByText('saves')).toBeTruthy();
        // Список навыков — одной строкой, через разделитель.
        expect(getByText(/stealth · sleight of hand · perception/)).toBeTruthy();
        // Оружие — объект в массиве: его поля читаются по именам.
        expect(getByText(/name dagger/)).toBeTruthy();
        expect(getByText(/damage 1d4\+dex/)).toBeTruthy();
    });

    it('draws the threshold sheet too — its own shape of sheet', async () => {
        const THRESHOLD_SHEET = {
            archetype: 'inspector',
            attrs: { body: 1, edge: 2, mind: 3, will: 1 },
            tags: [{ name: 'records', verbs: ['search', 'examine'], node_tags: ['indoors', 'archive'] }],
            abilities: ['read', 'deduce'],
        };

        const { getByText, queryByText } = await mount(THRESHOLD_SHEET);

        await waitFor(() => expect(getByText('SHEET')).toBeTruthy());
        // Характеристики порога — свои имена, и они тоже плиткой. Плитка
        // подписана листом, без пути к ней: BODY, а не ATTRS BODY.
        expect(getByText('BODY')).toBeTruthy();
        expect(getByText('MIND')).toBeTruthy();
        expect(queryByText('ATTRS BODY')).toBeNull();
        // Вложенный объект разворачивается в свои строки.
        expect(getByText('abilities')).toBeTruthy();
        expect(getByText(/read · deduce/)).toBeTruthy();
        // Тег со своими полями — одной строкой.
        expect(getByText(/name records/)).toBeTruthy();
    });

    it('an empty sheet draws nothing', async () => {
        const { toJSON } = await mount(undefined);
        expect(toJSON()).toBeNull();
    });
});
