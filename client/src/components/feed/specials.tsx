import React from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import Svg, { Circle, Line, Rect } from 'react-native-svg';

import { Text } from '@genie/ds';
import { useTheme } from '../../theme/ThemeContext';
import { Icon } from '../Icon';
import { TypingIndicator } from '../turnview/TypingIndicator';
import { Bubble } from './Bubble';
import { FeedPayload } from './types';

// Специальные элементы ленты: разделитель сцены, бросок, мини-карта, раскрытие, «печатает».

// SceneDivider — центральная линейка с подписью сцены («День 4 · Пещерный шёпот · 03:17»).
// Это единственный элемент, который по правилу «всё в пузыре» рисуется НЕ пузырём:
// разделитель — не сообщение, а структурная линейка ленты. Поэтому он помечен
// как исключение в правиле и в тестах инварианта.
export const SceneDivider: React.FC<{ payload: FeedPayload }> = ({ payload }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;

    return (
        <View style={styles.dividerRow} accessibilityRole="header">
            <View style={[styles.dividerRule, { backgroundColor: c.hairline ?? c.border }]} />
            <View style={[styles.dividerPill, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                <Text theme={theme} variant="mono" style={[styles.dividerText, { color: c.inkMuted ?? c.textSecondary }]}>
                    {payload.text ?? ''}
                </Text>
            </View>
            <View style={[styles.dividerRule, { backgroundColor: c.hairline ?? c.border }]} />
        </View>
    );
};

// PlayerRollBubble — компактная карточка броска на стороне игрока: подпись проверки,
// расклад по слагаемым, итог и чип успеха/промаха. Многострочная карточка — радиус 18,
// НЕ pill: круглые концы съедают текст (дизайн-система, §Shape).
export const PlayerRollBubble: React.FC<{ payload: FeedPayload }> = ({ payload }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const roll = payload.roll;
    const terms = roll?.terms ?? [];
    const tone = rollTone(roll?.tier, c);

    return (
        <Bubble
            side="player"
            background={c.surfaceHighlight}
            borderColor={c.stroke ?? c.border}
            style={styles.rollBubble}
        >
            <View style={styles.rollHead}>
                <Text theme={theme} variant="mono" style={[styles.rollLabel, { color: c.amberText ?? c.accent }]}>
                    {payload.text || 'БРОСОК'}
                </Text>
                {roll?.label ? (
                    <View style={[styles.rollChip, { backgroundColor: tone.fill }]}>
                        <Text theme={theme} variant="mono" style={[styles.rollChipText, { color: tone.fg }]}>
                            {roll.label.toUpperCase()}
                        </Text>
                    </View>
                ) : null}
            </View>
            {terms.length > 0 ? (
                <View style={styles.termsRow}>
                    {terms.map((t, i) => (
                        <Text key={i} theme={theme} variant="mono" style={[styles.term, { color: c.inkMuted ?? c.textSecondary }]}>
                            {t.label} {t.value >= 0 ? `+${t.value}` : t.value}
                        </Text>
                    ))}
                </View>
            ) : null}
            {roll?.target !== undefined ? (
                <Text theme={theme} variant="mono" style={[styles.target, { color: c.inkFaint ?? c.fadedText }]}>
                    ПРОТИВ {roll.target}
                </Text>
            ) : null}
        </Bubble>
    );
};

// InlineMapBubble — мини-превью карты на стороне Мастера. Тап открывает экран карты.
export const InlineMapBubble: React.FC<{ payload: FeedPayload; onPress?: () => void }> = ({ payload, onPress }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;

    const content = (
        <>
            <View style={styles.mapHead}>
                <Icon name="map" size={14} color={c.accent} />
                <Text theme={theme} variant="mono" style={[styles.mapLabel, { color: c.accent }]}>
                    КАРТА СЦЕНЫ
                </Text>
            </View>
            <View style={[styles.mapThumb, { backgroundColor: c.bgDeep ?? c.background, borderColor: c.stroke ?? c.border }]}>
                <Svg width="100%" height="100%" viewBox="0 0 100 56" preserveAspectRatio="none">
                    <Rect x={0} y={0} width={100} height={56} fill={c.bgDeep ?? c.background} />
                    {GRID.map((g, i) => (
                        <Line
                            key={`v${i}`}
                            x1={g}
                            y1={0}
                            x2={g}
                            y2={56}
                            stroke={c.stroke ?? c.border}
                            strokeWidth={0.3}
                        />
                    ))}
                    {GRID.map((g, i) => (
                        <Line
                            key={`h${i}`}
                            x1={0}
                            y1={g}
                            x2={100}
                            y2={g}
                            stroke={c.stroke ?? c.border}
                            strokeWidth={0.3}
                        />
                    ))}
                    <Circle cx={34} cy={30} r={4} fill={c.accent} opacity={0.9} />
                    <Circle cx={66} cy={20} r={3.4} fill={c.bloodAccent ?? c.attention} opacity={0.8} />
                </Svg>
            </View>
            {payload.text ? (
                <Text theme={theme} variant="body" style={{ color: c.text }}>
                    {payload.text}
                </Text>
            ) : null}
        </>
    );

    if (!onPress) {
        return (
            <Bubble side="gm" background={c.surface} borderColor={c.stroke ?? c.border}>
                {content}
            </Bubble>
        );
    }

    // Тот же пузырь с тем же хвостом — просто тапабельный: геометрия живёт в Bubble,
    // чтобы правило асимметричного хвоста не расходилось по коду.
    return (
        <Bubble side="gm" background={c.surface} borderColor={c.stroke ?? c.border}>
            <Pressable
                onPress={onPress}
                accessibilityRole="button"
                accessibilityLabel={payload.text || 'Открыть карту сцены'}
                style={({ pressed }) => [styles.mapPress, { opacity: pressed ? 0.85 : 1 }]}
            >
                {content}
            </Pressable>
        </Bubble>
    );
};

// RevealBubble — карточка раскрытия: портрет/предмет, который появляется впервые.
// Тот же пузырь, но с местом под портрет и подписью «ОТКРЫТИЕ».
export const RevealBubble: React.FC<{ payload: FeedPayload }> = ({ payload }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const reveal = payload.reveal;

    return (
        <Bubble side="gm" background={c.surface} borderColor={c.accent} style={styles.revealBubble}>
            <Text theme={theme} variant="mono" style={[styles.revealKicker, { color: c.accent }]}>
                {reveal?.kind === 'item' ? 'НАЙДЕНО' : 'ОТКРЫТИЕ'}
            </Text>
            <View style={[styles.portrait, { backgroundColor: c.bgDeep ?? c.background, borderColor: c.stroke ?? c.border }]}>
                <Icon name={reveal?.kind === 'item' ? 'anchor' : 'users'} size={26} color={c.inkFaint ?? c.fadedText} />
            </View>
            {reveal?.title ? (
                <Text theme={theme} variant="title" style={{ color: c.text }}>
                    {reveal.title}
                </Text>
            ) : null}
            {reveal?.subtitle ? (
                <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                    {reveal.subtitle}
                </Text>
            ) : null}
            {payload.text ? (
                <Text theme={theme} variant="body" style={{ color: c.inkSecondary ?? c.text }}>
                    {payload.text}
                </Text>
            ) : null}
        </Bubble>
    );
};

// TypingBubble — «Мастер печатает»: три точки в пузыре Мастера.
export const TypingBubble: React.FC<{ label?: string }> = ({ label }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;

    return (
        <Bubble side="gm" background={c.surface} borderColor={c.hairline ?? c.border}>
            {label ? (
                <Text theme={theme} variant="mono" style={[styles.speaker, { color: c.slate ?? c.inkMuted ?? c.textSecondary }]}>
                    {label}
                </Text>
            ) : null}
            <TypingIndicator color={c.accent} />
        </Bubble>
    );
};

/** Тон исхода броска по машинной ступени tier. */
const rollTone = (tier: string | undefined, c: any) => {
    switch (tier) {
        case 'crit':
        case 'success':
            return { fill: c.success ? `${c.success}33` : 'rgba(122,147,112,0.2)', fg: c.success ?? c.moss ?? c.amberText };
        case 'partial':
            return { fill: c.warning ? `${c.warning}2e` : 'rgba(196,122,44,0.18)', fg: c.warning ?? c.amberText };
        case 'fail':
            return { fill: c.error ? `${c.error}2e` : 'rgba(233,88,81,0.18)', fg: c.error ?? c.bloodAccent ?? c.attention };
        default:
            return { fill: c.surfaceAlt ?? c.surface, fg: c.inkMuted ?? c.textSecondary };
    }
};

/** Линии сетки мини-карты (доля от 100). */
const GRID = [14, 28, 42, 56, 70, 84];

const styles = StyleSheet.create({
    dividerRow: { flexDirection: 'row', alignItems: 'center', gap: 8, marginVertical: 4 },
    dividerRule: { flex: 1, height: 1 },
    dividerPill: { borderWidth: 1, borderRadius: 999, paddingHorizontal: 10, paddingVertical: 3 },
    dividerText: { fontSize: 10, letterSpacing: 0.6 },
    speaker: { fontSize: 9.5, letterSpacing: 1.2 },
    rollBubble: { gap: 6, maxWidth: '84%' },
    rollHead: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 8 },
    rollLabel: { fontSize: 9.5, letterSpacing: 1.2, flexShrink: 1 },
    rollChip: { borderRadius: 999, paddingHorizontal: 8, paddingVertical: 2 },
    rollChipText: { fontSize: 9, letterSpacing: 1 },
    termsRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
    term: { fontSize: 10.5, letterSpacing: 0.4 },
    target: { fontSize: 10 },
    mapPress: { gap: 6 },
    mapHead: { flexDirection: 'row', alignItems: 'center', gap: 6 },
    mapLabel: { fontSize: 9.5, letterSpacing: 1.2 },
    mapThumb: { height: 96, borderRadius: 12, borderWidth: 1, overflow: 'hidden' },
    revealBubble: { gap: 8, maxWidth: '84%' },
    revealKicker: { fontSize: 9.5, letterSpacing: 1.2 },
    portrait: {
        height: 108,
        borderRadius: 14,
        borderWidth: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
});
