import React from 'react';
import { Text as RNText, Pressable } from 'react-native';
import { fireEvent, render } from '@testing-library/react-native';

jest.mock('@react-native-async-storage/async-storage', () =>
    require('@react-native-async-storage/async-storage/jest/async-storage-mock'),
);
jest.mock('expo-font', () => ({
    useFonts: () => [true, null],
}));

import {
    coralEmberDarkTheme,
    coralEmberFonts,
    coralEmberLightTheme,
    coralEmberThemes,
    defaultThemeName,
    interFamilyForWeight,
    mixHex,
    themes,
    withAlpha,
} from '../index';
import { APP_FONTS } from '../fonts';
import { fontFamilies as nightDetectiveFonts } from '../nightDetective';
import { ThemeProvider, useTheme } from '../ThemeContext';

describe('Coral Ember design tokens (dark + light)', () => {
    it('registers coralEmberDark and coralEmberLight alongside existing themes', () => {
        expect(themes.coralEmberDark).toBe(coralEmberDarkTheme);
        expect(themes.coralEmberLight).toBe(coralEmberLightTheme);
        expect(themes.tokyoNight).toBeDefined();
        expect(themes.darkMinimal).toBeDefined();
        expect(themes.nightDetective).toBeDefined();
        expect(coralEmberThemes.dark).toBe(coralEmberDarkTheme);
        expect(coralEmberThemes.light).toBe(coralEmberLightTheme);
        expect(defaultThemeName).toBe('coralEmberDark');
    });

    it('matches exact dark palette values from the redesign spec', () => {
        const c = coralEmberDarkTheme.colors;
        expect(coralEmberDarkTheme.variant).toBe('dark');
        // bg scale
        expect([c.bg0, c.bg1, c.bg2]).toEqual(['#13100f', '#1f1917', '#2b2320']);
        expect(c.background).toBe('#13100f');
        expect(c.surface).toBe('#1f1917');
        expect(c.surfaceAlt).toBe('#2b2320');
        // border
        expect(c.border).toBe('#40332e');
        // fg scale
        expect([c.fg0, c.fg1, c.fg2]).toEqual(['#f0e4e0', '#a08f88', '#70605a']);
        expect(c.textPrimary).toBe('#f0e4e0');
        expect(c.textSecondary).toBe('#a08f88');
        expect(c.fadedText).toBe('#70605a');
        // accent (coral)
        expect(c.accent).toBe('#f87171');
        // semantic (ok / warn / ally)
        expect(c.ok).toBe('#4ade80');
        expect(c.success).toBe('#4ade80');
        expect(c.warn).toBe('#fbbf24');
        expect(c.warning).toBe('#fbbf24');
        expect(c.ally).toBe('#60a5fa');
        expect(c.info).toBe('#60a5fa');
        // tinted NPC bubble: mix(accent 12%, bg2) + 35% accent border
        expect(c.npcBubbleBg).toBe(mixHex('#f87171', '#2b2320', 0.12));
        expect(c.npcBubbleBg).toBe('#442c2a');
        expect(c.npcBubbleBorder).toBe(withAlpha('#f87171', 0.35));
    });

    it('matches exact light palette values from the redesign spec', () => {
        const c = coralEmberLightTheme.colors;
        expect(coralEmberLightTheme.variant).toBe('light');
        // bg scale
        expect([c.bg0, c.bg1, c.bg2]).toEqual(['#f5f0ec', '#ebe4dd', '#ddd3c8']);
        expect(c.background).toBe('#f5f0ec');
        expect(c.surface).toBe('#ebe4dd');
        expect(c.surfaceAlt).toBe('#ddd3c8');
        // border
        expect(c.border).toBe('#c7b9ad');
        // fg scale
        expect([c.fg0, c.fg1, c.fg2]).toEqual(['#1f1917', '#6b5f57', '#9a8c82']);
        expect(c.textPrimary).toBe('#1f1917');
        expect(c.textSecondary).toBe('#6b5f57');
        expect(c.fadedText).toBe('#9a8c82');
        // accent (coral)
        expect(c.accent).toBe('#c23838');
        // semantic (ok / warn / ally)
        expect(c.ok).toBe('#2e7d4a');
        expect(c.success).toBe('#2e7d4a');
        expect(c.warn).toBe('#a67208');
        expect(c.warning).toBe('#a67208');
        expect(c.ally).toBe('#2d5f9e');
        expect(c.info).toBe('#2d5f9e');
        // tinted NPC bubble: mix(accent 12%, bg2) + 35% accent border
        expect(c.npcBubbleBg).toBe(mixHex('#c23838', '#ddd3c8', 0.12));
        expect(c.npcBubbleBg).toBe('#dac0b7');
        expect(c.npcBubbleBorder).toBe(withAlpha('#c23838', 0.35));
    });

    it('maintains full token key parity between dark and light variants', () => {
        const keys = (obj: object | undefined) => Object.keys(obj ?? {}).sort();
        expect(keys(coralEmberDarkTheme.colors)).toEqual(keys(coralEmberLightTheme.colors));
        expect(keys(coralEmberDarkTheme.palette)).toEqual(keys(coralEmberLightTheme.palette));
        expect(keys(coralEmberDarkTheme.effects)).toEqual(keys(coralEmberLightTheme.effects));
        expect(keys(coralEmberDarkTheme.radius)).toEqual(keys(coralEmberLightTheme.radius));
        expect(keys(coralEmberDarkTheme.shapes)).toEqual(keys(coralEmberLightTheme.shapes));
        expect(keys(coralEmberDarkTheme.typography)).toEqual(keys(coralEmberLightTheme.typography));
        expect(keys(coralEmberDarkTheme.fonts)).toEqual(keys(coralEmberLightTheme.fonts));
    });

    it('encodes pill-shape, asymmetric bubble tail, and multi-row card conventions', () => {
        for (const t of [coralEmberDarkTheme, coralEmberLightTheme]) {
            expect(t.radius.pill).toBe(999);
            expect(t.radius.lg).toBe(18);
            expect(t.radius.xl).toBe(20);
            expect(t.shapes?.pill).toBe(999);
            expect(t.shapes?.card).toBe(18);
            expect(t.shapes?.cardLg).toBe(20);
            expect(t.shapes?.bubble.gm).toEqual({
                borderTopLeftRadius: 4,
                borderTopRightRadius: 22,
                borderBottomRightRadius: 22,
                borderBottomLeftRadius: 22,
            });
            expect(t.shapes?.bubble.npc).toEqual({
                borderTopLeftRadius: 4,
                borderTopRightRadius: 22,
                borderBottomRightRadius: 22,
                borderBottomLeftRadius: 22,
            });
            expect(t.shapes?.bubble.player).toEqual({
                borderTopLeftRadius: 22,
                borderTopRightRadius: 22,
                borderBottomRightRadius: 4,
                borderBottomLeftRadius: 22,
            });
        }
    });

    it('defines dock shadows matching the dark and light specs', () => {
        expect(coralEmberDarkTheme.effects?.dockShadow).toMatchObject({
            shadowColor: '#000000',
            shadowOffset: { width: 0, height: 6 },
            shadowOpacity: 0.35,
            shadowRadius: 20,
        });
        expect(coralEmberLightTheme.effects?.dockShadow).toMatchObject({
            shadowColor: '#1f1917',
            shadowOffset: { width: 0, height: 4 },
            shadowOpacity: 0.12,
            shadowRadius: 16,
        });
    });

    it('registers Inter (400/500/600/700) and JetBrains Mono fonts with no italic defaults', () => {
        const registered = new Set(Object.keys(APP_FONTS));
        for (const family of Object.values(coralEmberFonts)) {
            expect(registered.has(family)).toBe(true);
        }
        // Keep legacy nightDetective fonts registered too.
        for (const family of Object.values(nightDetectiveFonts)) {
            expect(registered.has(family)).toBe(true);
        }

        // Default typography variants must never use italic.
        for (const variant of Object.values(coralEmberDarkTheme.typography)) {
            expect(variant.fontFamily.toLowerCase()).not.toContain('italic');
        }
        expect(coralEmberDarkTheme.typography.body.fontFamily).toBe('Inter_400Regular');
        expect(coralEmberDarkTheme.typography.caption.fontFamily).toBe('Inter_500Medium');
        expect(coralEmberDarkTheme.typography.title.fontFamily).toBe('Inter_600SemiBold');
        expect(coralEmberDarkTheme.typography.display.fontFamily).toBe('Inter_700Bold');
        expect(coralEmberDarkTheme.typography.mono.fontFamily).toBe('JetBrainsMono_500Medium');

        expect(interFamilyForWeight('400')).toBe('Inter_400Regular');
        expect(interFamilyForWeight('500')).toBe('Inter_500Medium');
        expect(interFamilyForWeight('600')).toBe('Inter_600SemiBold');
        expect(interFamilyForWeight('700')).toBe('Inter_700Bold');
    });

    it('switches cleanly between coralEmberDark and coralEmberLight via ThemeProvider', async () => {
        function Probe() {
            const { themeName, variant, theme, shapes, setTheme } = useTheme();
            return (
                <>
                    <RNText testID="summary">
                        {`${themeName}|${variant}|${theme.bg0}|${theme.accent}|${shapes.bubble.player.borderBottomRightRadius}`}
                    </RNText>
                    <Pressable testID="to-light" onPress={() => setTheme('coralEmberLight')} />
                </>
            );
        }

        const { getByTestId } = await render(
            <ThemeProvider>
                <Probe />
            </ThemeProvider>,
        );

        expect(getByTestId('summary').props.children).toBe(
            'coralEmberDark|dark|#13100f|#f87171|4',
        );

        await fireEvent.press(getByTestId('to-light'));

        expect(getByTestId('summary').props.children).toBe(
            'coralEmberLight|light|#f5f0ec|#c23838|4',
        );
    });
});
