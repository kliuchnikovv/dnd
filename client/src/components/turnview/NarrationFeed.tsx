import React from 'react';
import { Pressable, StyleSheet, View } from 'react-native';

import { Text } from '@genie/ds';
import { useTheme } from '../../theme/ThemeContext';
import { Block, Resolution } from '../../turnview/types';
import { Icon } from '../Icon';
import { StreamingCursor } from './StreamingCursor';
import { TypingIndicator } from './TypingIndicator';
import { ResolutionCard } from './ResolutionCard';

// NarrationFeed — лента чата с пузырями (asymmetric tails: GM/NPC 4/22/22/22,
// игрок 22/22/4/22). Клиент по тексту не навигирует и рендерит только дескрипторы.

export interface NarrationFeedProps {
    narration?: Block[];
    /** Заголовок сцены для разделителя в начале ленты. */
    sceneTitle?: string;
    onOpenMap?: () => void;
}

export const NarrationFeed: React.FC<NarrationFeedProps> = ({ narration, sceneTitle, onOpenMap }) => {
    const { descriptor: theme, shapes } = useTheme();
    const c = theme.colors;
    if (!narration || narration.length === 0) return null;

    return (
        <View style={styles.feed}>
            {sceneTitle ? (
                <View style={styles.dividerRow}>
                    <View style={[styles.dividerRule, { backgroundColor: c.hairline ?? c.border }]} />
                    <View style={[styles.dividerPill, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                        <Text theme={theme} variant="mono" style={[styles.dividerText, { color: c.inkMuted ?? c.textSecondary }]}>
                            {sceneTitle}
                        </Text>
                    </View>
                    <View style={[styles.dividerRule, { backgroundColor: c.hairline ?? c.border }]} />
                </View>
            ) : null}

            {narration.map((b, i) => {
                if (b.kind === 'scene_divider') {
                    return (
                        <View key={i} style={styles.dividerRow}>
                            <View style={[styles.dividerRule, { backgroundColor: c.hairline ?? c.border }]} />
                            <View style={[styles.dividerPill, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                                <Text theme={theme} variant="mono" style={[styles.dividerText, { color: c.inkMuted ?? c.textSecondary }]}>
                                    {b.text}
                                </Text>
                            </View>
                            <View style={[styles.dividerRule, { backgroundColor: c.hairline ?? c.border }]} />
                        </View>
                    );
                }

                // Бросок хода — компактная карточка на стороне игрока.
                if (b.kind === 'resolution') {
                    const res = (b as { resolution?: Resolution }).resolution;
                    return (
                        <View key={i} style={styles.playerRollWrap}>
                            <ResolutionCard resolution={res} />
                        </View>
                    );
                }

                // Системная строка (отказ/сбой): тихая пилюля по центру.
                if (b.kind === 'system') {
                    return (
                        <View key={i} style={[styles.systemPill, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                            <Text theme={theme} variant="mono" style={[styles.system, { color: c.inkFaint ?? c.textSecondary }]}>
                                {b.text}
                            </Text>
                        </View>
                    );
                }

                // Инлайн-карта (пузырь на стороне Мастера, тап открывает карту).
                if (b.kind === 'inline_map') {
                    return (
                        <Pressable
                            key={i}
                            onPress={onOpenMap}
                            style={({ pressed }) => [
                                styles.gmBubble,
                                shapes.bubble.gm,
                                {
                                    backgroundColor: c.surface,
                                    borderColor: c.stroke ?? c.border,
                                    opacity: pressed ? 0.85 : 1,
                                },
                            ]}
                        >
                            <View style={styles.inlineMapHead}>
                                <Icon name="map" size={14} color={c.accent} />
                                <Text theme={theme} variant="mono" style={[styles.speaker, { color: c.accent }]}>
                                    SCENE MAP
                                </Text>
                            </View>
                            <Text theme={theme} variant="body" style={{ color: c.text }}>
                                {b.text}
                            </Text>
                        </Pressable>
                    );
                }

                // Проза ещё не пошла (пустой streaming-блок) — «Мастер печатает».
                const isPending = !!b.streaming && b.text.trim() === '';

                if (b.kind === 'player') {
                    return (
                        <View
                            key={i}
                            style={[
                                styles.playerBubble,
                                shapes.bubble.player,
                                {
                                    backgroundColor: c.surfaceHighlight,
                                    borderColor: c.stroke ?? c.border,
                                },
                            ]}
                        >
                            <Text theme={theme} variant="mono" style={[styles.speaker, { color: c.amberText ?? c.accent }]}>
                                YOU
                            </Text>
                            <Text theme={theme} variant="body" style={{ color: c.text }}>
                                {b.text}
                            </Text>
                        </View>
                    );
                }

                if (b.kind === 'npc') {
                    return (
                        <View
                            key={i}
                            style={[
                                styles.npcBubble,
                                shapes.bubble.npc,
                                {
                                    backgroundColor: c.npcBubbleBg ?? c.amberFill ?? c.surfaceAlt,
                                    borderColor: c.npcBubbleBorder ?? c.accent,
                                },
                            ]}
                        >
                            {b.speaker ? (
                                <View style={styles.npcChip}>
                                    <Text theme={theme} variant="mono" style={[styles.speaker, { color: c.amberText ?? c.accent }]}>
                                        {b.speaker.name.toUpperCase()}
                                    </Text>
                                </View>
                            ) : null}
                            {isPending ? (
                                <TypingIndicator color={c.accent} />
                            ) : (
                                <Text theme={theme} variant="body" style={{ color: c.text }}>
                                    {b.text}
                                    {b.streaming ? <StreamingCursor color={c.accent} /> : null}
                                </Text>
                            )}
                        </View>
                    );
                }

                // gm, reveal и неизвестное — пузырь Мастера слева (4 22 22 22).
                return (
                    <View
                        key={i}
                        style={[
                            styles.gmBubble,
                            shapes.bubble.gm,
                            {
                                backgroundColor: c.surface,
                                borderColor: c.hairline ?? c.border,
                            },
                        ]}
                    >
                        <Text theme={theme} variant="mono" style={[styles.speaker, { color: c.slate ?? c.inkMuted ?? c.textSecondary }]}>
                            {b.kind === 'reveal' ? 'DISCOVERY' : 'GM'}
                        </Text>
                        {isPending ? (
                            <TypingIndicator color={c.accent} />
                        ) : (
                            <Text theme={theme} variant="body" style={{ color: c.inkSecondary ?? c.text }}>
                                {b.text}
                                {b.streaming ? <StreamingCursor color={c.accent} /> : null}
                            </Text>
                        )}
                    </View>
                );
            })}
        </View>
    );
};

const styles = StyleSheet.create({
    feed: { gap: 10 },
    dividerRow: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 8,
        marginVertical: 4,
    },
    dividerRule: { flex: 1, height: 1 },
    dividerPill: {
        borderWidth: 1,
        borderRadius: 999,
        paddingHorizontal: 10,
        paddingVertical: 3,
    },
    dividerText: { fontSize: 10, letterSpacing: 0.6 },
    gmBubble: {
        alignSelf: 'flex-start',
        maxWidth: '88%',
        borderWidth: 1,
        borderTopLeftRadius: 4,
        borderTopRightRadius: 22,
        borderBottomRightRadius: 22,
        borderBottomLeftRadius: 22,
        paddingHorizontal: 14,
        paddingVertical: 10,
        gap: 4,
    },
    npcBubble: {
        alignSelf: 'flex-start',
        maxWidth: '88%',
        borderWidth: 1,
        borderTopLeftRadius: 4,
        borderTopRightRadius: 22,
        borderBottomRightRadius: 22,
        borderBottomLeftRadius: 22,
        paddingHorizontal: 14,
        paddingVertical: 10,
        gap: 4,
    },
    npcChip: { flexDirection: 'row', alignItems: 'center' },
    playerBubble: {
        alignSelf: 'flex-end',
        maxWidth: '84%',
        borderWidth: 1,
        borderTopLeftRadius: 22,
        borderTopRightRadius: 22,
        borderBottomRightRadius: 4,
        borderBottomLeftRadius: 22,
        paddingHorizontal: 14,
        paddingVertical: 10,
        gap: 3,
    },
    playerRollWrap: {
        alignSelf: 'flex-end',
        maxWidth: '88%',
    },
    systemPill: {
        alignSelf: 'center',
        borderWidth: 1,
        borderRadius: 999,
        paddingHorizontal: 12,
        paddingVertical: 4,
    },
    system: { fontSize: 11, textAlign: 'center', letterSpacing: 0.3 },
    inlineMapHead: { flexDirection: 'row', alignItems: 'center', gap: 6 },
    speaker: { fontSize: 9.5, letterSpacing: 1.2 },
});
