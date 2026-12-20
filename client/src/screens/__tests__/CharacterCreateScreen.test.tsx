import React from 'react';
import { render, fireEvent, waitFor } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);
// react-native-safe-area-context в jsdom-окружении без реального layout не
// резолвит insets и держит дерево пустым (см. пакетный jest/mock.tsx) —
// подменяем на него, чтобы useSafeAreaInsets() внутри экрана сразу отдавал нули.
jest.mock('react-native-safe-area-context', () => require('react-native-safe-area-context/jest/mock').default);
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { ThemeProvider } from '../../theme/ThemeContext';
import { CharacterCreateScreen } from '../CharacterCreateScreen';
import { useCharacters } from '../../state/characters';
import { createCharacter, listArchetypes } from '../../net/charactersClient';

// The catalogue and the character come from the server: the sheet is the
// rule's own language, and the client does not build one.
jest.mock('../../net/charactersClient', () => ({
    listArchetypes: jest.fn(),
    createCharacter: jest.fn(),
}));

// The token comes from the secure store; in the test it is a stub with one.
jest.mock('../../auth/tokenStore', () => ({
    secureTokenStore: {
        load: jest.fn().mockResolvedValue({ accessToken: 'tok', refreshToken: 'r', expiresAt: 0 }),
    },
}));

const mockList = listArchetypes as jest.MockedFunction<typeof listArchetypes>;
const mockCreate = createCharacter as jest.MockedFunction<typeof createCharacter>;

// Настоящий add сторa — подменять его надо явно, иначе подмена переживёт тест.
const realAdd = useCharacters.getState().add;

const dnd5eCatalogue = {
    rule_name: 'D&D 5e',
    stat_budget: 72,
    stat_max: 16,
    archetypes: [
        {
            id: 'fighter', name: 'Файтер', blurb: 'Heavy armour and a steady hand.',
            stats: [{ label: 'Str', value: 16 }],
            tags: ['armour', 'sword'],
        },
        {
            id: 'rogue', name: 'Рог', blurb: 'A shadow between shadows.',
            stats: [{ label: 'Dex', value: 16 }],
            tags: ['stealth', 'dagger'],
        },
    ],
};

const thresholdCatalogue = {
    rule_name: 'Порог',
    stat_budget: 4,
    stat_max: 3,
    archetypes: [
        {
            id: 'a.inspector', name: 'Инспектор', blurb: 'Читает бумаги и людей.',
            stats: [{ label: 'внимание', value: 3 }],
            tags: ['архив'],
        },
    ],
};

// Экран трёхшаговый: правила → архетип → имя. Каталог архетипов приходит с
// сервера, и персонаж создаётся там же — клиент только показывает и шлёт
// выбранный id.
function mount(props: { onDone?: (id?: string) => void; onCancel?: () => void } = {}) {
    return render(
        <SafeAreaProvider>
            <ThemeProvider>
                <CharacterCreateScreen {...props} />
            </ThemeProvider>
        </SafeAreaProvider>,
    );
}

describe('CharacterCreateScreen', () => {
    beforeEach(() => {
        // Настоящий add: подмена в одном тесте не должна пережить его.
        useCharacters.setState({ characters: [], add: realAdd });
        mockList.mockImplementation(async (ruleset: string) =>
            ruleset === 'dnd5e' ? dnd5eCatalogue : thresholdCatalogue,
        );
        mockCreate.mockResolvedValue({
            id: 'chr_1', name: 'Аня', ruleset: 'dnd5e', archetype: 'rogue',
            stats: [], tags: [],
        });
    });

    afterEach(() => {
        jest.clearAllMocks();
    });

    it('шаг 1: рендерит обе карточки ruleset — «Threshold» и «D&D 5e»', async () => {
        const { getByText } = await mount();
        expect(getByText('Threshold')).toBeTruthy();
        expect(getByText('D&D 5e')).toBeTruthy();
    });

    it('архетипы берутся с сервера, а не из фикстуры клиента', async () => {
        const { getByText } = await mount();
        await fireEvent.press(getByText('D&D 5e'));

        await waitFor(() => expect(mockList).toHaveBeenCalledWith('dnd5e'));
        expect(getByText('Файтер')).toBeTruthy();
        expect(getByText('Рог')).toBeTruthy();
    });

    it('серверный каталог показывается — свои архетипы клиент не рисует', async () => {
        mockList.mockResolvedValue({
            rule_name: 'D&D 5e', stat_budget: 72, stat_max: 16,
            archetypes: [{
                id: 'wizard', name: 'Волшебник', blurb: 'Only the server knows this one.',
                stats: [], tags: [],
            }],
        });
        const { getByText, queryByText } = await mount();
        await fireEvent.press(getByText('D&D 5e'));

        await waitFor(() => expect(getByText('Волшебник')).toBeTruthy());
        expect(queryByText('Файтер')).toBeNull();
    });

    it('ошибка каталога видна игроку, а не молчит', async () => {
        mockList.mockRejectedValue(new Error('characters: archetypes -> 500'));
        const { getByText } = await mount();
        await fireEvent.press(getByText('D&D 5e'));

        await waitFor(() => expect(getByText(/archetypes -> 500/)).toBeTruthy());
    });

    it('персонаж создаётся на сервере: клиент шлёт имя, ruleset и id архетипа', async () => {
        const addSpy = jest.fn().mockResolvedValue(undefined);
        useCharacters.setState({ add: addSpy });

        const { getByText, getByPlaceholderText } = await mount();

        await fireEvent.press(getByText('D&D 5e'));
        await waitFor(() => expect(getByText('Рог')).toBeTruthy());
        await fireEvent.press(getByText('Рог'));
        await fireEvent.changeText(getByPlaceholderText("the detective's name"), 'Аня');
        await fireEvent.press(getByText('create'));

        await waitFor(() => expect(mockCreate).toHaveBeenCalled());
        // The id the archetype is known by, and the name the player typed.
        const [token, name, ruleset, archetype] = mockCreate.mock.calls[0];
        expect(typeof token).toBe('string');
        expect(name).toBe('Аня');
        expect(ruleset).toBe('dnd5e');
        expect(archetype).toBe('rogue');
    });

    it('созданный персонаж попадает в стор с id сервера', async () => {
        // Настоящий add: запись кладётся в стор с id, который вернул сервер.
        const { getByText, getByPlaceholderText } = await mount();

        await fireEvent.press(getByText('D&D 5e'));
        await waitFor(() => expect(getByText('Рог')).toBeTruthy());
        await fireEvent.press(getByText('Рог'));
        await fireEvent.changeText(getByPlaceholderText("the detective's name"), 'Аня');
        await fireEvent.press(getByText('create'));

        await waitFor(() => expect(mockCreate).toHaveBeenCalled());
        const record = useCharacters.getState().characters;
        expect(record).toHaveLength(1);
        expect(record[0].id).toBe('chr_1');
    });

    it('Cancel button on Step 1 calls onCancel and completion passes created id to onDone', async () => {
        const onCancel = jest.fn();
        const onDone = jest.fn();
        const { getByText, getByPlaceholderText } = await mount({ onCancel, onDone });

        await fireEvent.press(getByText('Cancel'));
        expect(onCancel).toHaveBeenCalledTimes(1);

        await fireEvent.press(getByText('D&D 5e'));
        await waitFor(() => expect(getByText('Рог')).toBeTruthy());
        await fireEvent.press(getByText('Рог'));
        await fireEvent.changeText(getByPlaceholderText("the detective's name"), 'Аня');
        await fireEvent.press(getByText('create'));

        await waitFor(() => expect(onDone).toHaveBeenCalledWith('chr_1'));
    });
});
