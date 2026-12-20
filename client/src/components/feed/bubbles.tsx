import React from 'react';
import { StyleSheet, View } from 'react-native';

import { Text } from '@genie/ds';
import { useTheme } from '../../theme/ThemeContext';
import { StreamingCursor } from '../turnview/StreamingCursor';
import { TypingIndicator } from '../turnview/TypingIndicator';
import { Bubble } from './Bubble';
import { FeedPayload } from './types';

// Рендереры элементов ленты. Каждый kind — свой компонент; общий каркас (пузырь с
// асимметричным хвостом) задаёт Bubble. Ни один элемент не рисуется вне пузыря.

// NarrationBubble — проза Мастера. Тонкая моно-подпись голоса и сам текст.
// streaming → курсор в конце строки.
export const NarrationBubble: React.FC<{ payload: FeedPayload; label?: string }> = ({ payload, label }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const text = payload.text ?? '';
    const pending = !!payload.streaming && text.trim() === '';
    // Пустой элемент без стриминга — нечего рисовать: пустой пузырь в ленте — мусор.
    if (!pending && text.trim() === '') return null;

    return (
        <Bubble side="gm" background={c.surface} borderColor={c.hairline ?? c.border}>
            {label ? (
                <Text theme={theme} variant="mono" style={[styles.speaker, { color: c.slate ?? c.inkMuted ?? c.textSecondary }]}>
                    {label}
                </Text>
            ) : null}
            {pending ? (
                <TypingIndicator color={c.accent} />
            ) : (
                <Text theme={theme} variant="body" style={{ color: c.inkSecondary ?? c.text }}>
                    {text}
                    {payload.streaming ? <StreamingCursor color={c.accent} /> : null}
                </Text>
            )}
        </Bubble>
    );
};

// NpcLineBubble — реплика NPC: тонированный акцентом пузырь с чипом имени над текстом.
// Тон — смесь акцента с поверхностью; рамка — акцент на 35% (читается как «свой голос»).
export const NpcLineBubble: React.FC<{ payload: FeedPayload }> = ({ payload }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const text = payload.text ?? '';
    const pending = !!payload.streaming && text.trim() === '';

    return (
        <Bubble side="npc" background={c.amberFill ?? c.surfaceAlt} borderColor={c.accent}>
            {payload.speaker?.name ? (
                <View style={[styles.npcChip, { backgroundColor: c.accent }]}>
                    <Text theme={theme} variant="mono" style={[styles.npcChipText, { color: c.background }]}>
                        {payload.speaker.name.toUpperCase()}
                    </Text>
                </View>
            ) : null}
            {pending ? (
                <TypingIndicator color={c.accent} />
            ) : (
                <Text theme={theme} variant="body" style={{ color: c.text }}>
                    {text}
                    {payload.streaming ? <StreamingCursor color={c.accent} /> : null}
                </Text>
            )}
        </Bubble>
    );
};

// PlayerTextBubble — реплика игрока: пузырь справа, подпись «ВЫ» моно-шрифтом.
export const PlayerTextBubble: React.FC<{ payload: FeedPayload }> = ({ payload }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;

    return (
        <Bubble side="player" background={c.surfaceHighlight} borderColor={c.stroke ?? c.border}>
            <Text theme={theme} variant="mono" style={[styles.speaker, { color: c.amberText ?? c.accent }]}>
                ВЫ
            </Text>
            <Text theme={theme} variant="body" style={{ color: c.text }}>
                {payload.text ?? ''}
            </Text>
        </Bubble>
    );
};

const styles = StyleSheet.create({
    speaker: { fontSize: 9.5, letterSpacing: 1.2 },
    npcChip: {
        alignSelf: 'flex-start',
        borderRadius: 999,
        paddingHorizontal: 8,
        paddingVertical: 2,
    },
    npcChipText: { fontSize: 9, letterSpacing: 1 },
});
