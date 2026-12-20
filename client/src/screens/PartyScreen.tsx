import React, { useCallback, useEffect, useState } from 'react';
import { ActivityIndicator, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { useAppStore } from '../state/store';
import { CharacterSheet, getCharacter } from '../net/charactersClient';
import { secureTokenStore } from '../auth/tokenStore';
import { TurnView } from '../turnview/types';

// PartyScreen — партия, то есть ОТРЯД игрока.
//
// В партии — тот, кто с игроком: сам герой и его спутники. NPC сцены (Уле,
// рыбак, Берн, стражник) в партии НЕ состоят: они часть дела, приходят и
// уходят по ходу сцены, и звать их в отряд — значит врать игроку.
//
// Сейчас партия — это один герой (ADR-0005: «одиночная игра — партия из
// одного»). Спутники появятся вместе с кооперативной очередью ходов; до
// тогда вкладка показывает героя, а не пустоту.
//
// Отношение к NPC — не признак партийности: disposition означает симпатию, а
// не «свой». Нильс (disposition 1) — посыльный, а не спутник.

export interface PartyScreenProps {
    view: TurnView;
}

export const PartyScreen: React.FC<PartyScreenProps> = ({ view }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const characterId = useAppStore((s) => s.characterId);

    const [sheet, setSheet] = useState<CharacterSheet | null>(null);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const load = useCallback(async () => {
        if (!characterId) {
            setSheet(null);
            setError(null);
            return;
        }
        setLoading(true);
        setError(null);
        try {
            const tokens = await secureTokenStore.load();
            if (!tokens) {
                setError('Sign in to see your party.');
                setSheet(null);
                return;
            }
            const got = await getCharacter(tokens.accessToken, characterId);
            setSheet(got);
        } catch (e) {
            setSheet(null);
            setError((e as Error).message);
        } finally {
            setLoading(false);
        }
    }, [characterId]);

    useEffect(() => {
        void load();
    }, [load]);

    // Спутники — те, кто помечен как спутник, а не NPC сцены. Сейчас в модели
    // такого вида нет: присутствующие в сцене — NPC. Поэтому список пуст, и
    // показывать его нечего.
    const companions = (view.participants ?? []).filter((w) => isCompanion(w.id));

    return (
        <ScrollView
            style={styles.root}
            contentContainerStyle={[styles.content, { paddingTop: insets.top + 16, paddingBottom: insets.bottom + 20 }]}
            showsVerticalScrollIndicator={false}
        >
            <Text theme={theme} variant="display" style={{ color: c.text }}>
                Party
            </Text>

            {!characterId ? (
                <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                    No character in this session yet.
                </Text>
            ) : loading && !sheet ? (
                <View style={styles.center}>
                    <ActivityIndicator color={c.accent} />
                </View>
            ) : error ? (
                <View style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                    <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                        {error}
                    </Text>
                </View>
            ) : sheet ? (
                <>
                    <View style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                        <View style={styles.cardHead}>
                            <Text theme={theme} variant="mono" style={[styles.cardLabel, { color: c.inkMuted }]}>
                                HERO
                            </Text>
                            {sheet.archetype ? (
                                <Text theme={theme} variant="mono" style={{ color: c.inkMuted ?? c.textSecondary }}>
                                    {sheet.archetype.toUpperCase()}
                                </Text>
                            ) : null}
                        </View>
                        <Text theme={theme} variant="title" style={{ color: c.text }}>
                            {sheet.name}
                        </Text>
                    </View>

                    {companions.length > 0 ? (
                        companions.map((w) => (
                            <View
                                key={w.id}
                                style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}
                            >
                                <Text theme={theme} variant="mono" style={[styles.cardLabel, { color: c.inkMuted }]}>
                                    COMPANION
                                </Text>
                                <Text theme={theme} variant="title" style={{ color: c.text }}>
                                    {w.name}
                                </Text>
                            </View>
                        ))
                    ) : (
                        <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                            You travel alone for now.
                        </Text>
                    )}
                </>
            ) : null}
        </ScrollView>
    );
};

// isCompanion — спутник ли это.
//
// В модели спутников нет: присутствующие — NPC сцены, а id игрока — 'pc'.
// Фильтр оставлен явным, чтобы появление спутников не выглядело как
// случайность: «свой» отличается от NPC сцены, даже если у обоих
// disposition = 0.
function isCompanion(id: string): boolean {
    return id.startsWith('companion:');
}

const styles = StyleSheet.create({
    root: { flex: 1 },
    content: { paddingHorizontal: 16, gap: 12 },
    center: { paddingVertical: 32, alignItems: 'center' },
    card: { borderWidth: 1, borderRadius: 18, padding: 14, gap: 4 },
    cardHead: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', gap: 8 },
    cardLabel: { fontSize: 9.5, letterSpacing: 1.4 },
});
