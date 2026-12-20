import React from 'react';
import { ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { TurnView } from '../turnview/types';
import { Avatar } from '../components/turnview/Participants';

// PartyScreen — спутники игрока.
//
// Вкладка «Партия» — это ОТРЯД, а не «кто стоит в комнате». NPC сцены (Уле,
// рыбак, стражник) — часть дела, а не партия: они появляются и исчезают по
// ходу сцены, и звать их в «партию» значит врать игроку.
//
// Кто в партии — по знаку расположения (disposition): свои (>= 0). Чужие
// (< 0) — не спутники, и их здесь тоже нет: враг в партии — не спутник.

export interface PartyScreenProps {
    view: TurnView;
}

export const PartyScreen: React.FC<PartyScreenProps> = ({ view }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();

    const companions = (view.participants ?? []).filter((w) => w.disposition >= 0);

    return (
        <ScrollView
            style={styles.root}
            contentContainerStyle={[styles.content, { paddingTop: insets.top + 16, paddingBottom: insets.bottom + 20 }]}
            showsVerticalScrollIndicator={false}
        >
            <Text theme={theme} variant="display" style={{ color: c.text }}>
                Party
            </Text>

            {companions.length === 0 ? (
                <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                    You travel alone for now.
                </Text>
            ) : (
                companions.map((w) => (
                    <View
                        key={w.id}
                        style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}
                    >
                        <Avatar who={w} size={40} />
                        <View style={styles.cardText}>
                            <Text theme={theme} variant="title" style={{ color: c.text }}>
                                {w.name}
                            </Text>
                            <Text theme={theme} variant="mono" style={{ color: c.inkMuted ?? c.textSecondary }}>
                                {dispositionLabel(w.disposition)}
                            </Text>
                        </View>
                    </View>
                ))
            )}
        </ScrollView>
    );
};

// dispositionLabel — как спутник к игроку, словами. Ноль — «свой», положительное
// — ближе, отрицательное — враждебно (но таких в партии нет).
function dispositionLabel(disposition: number): string {
    if (disposition > 0) return 'ALLY';
    return 'COMPANION';
}

const styles = StyleSheet.create({
    root: { flex: 1 },
    content: { paddingHorizontal: 16, gap: 12 },
    card: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 12,
        borderWidth: 1,
        borderRadius: 18,
        padding: 14,
    },
    cardText: { flex: 1, gap: 2 },
});
