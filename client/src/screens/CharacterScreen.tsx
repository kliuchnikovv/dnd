import React, { useCallback, useEffect, useState } from 'react';
import { ActivityIndicator, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { useAppStore } from '../state/store';
import { CharacterSheet, getCharacter } from '../net/charactersClient';
import { secureTokenStore } from '../auth/tokenStore';
import { TurnView } from '../turnview/types';

// CharacterScreen — лист героя.
//
// Экран про ИГРОКА: кто он, что у него есть, как он выглядит. Не про сцену:
// варианты действий («talk to Уле») и панель дела — это содержимое чата, а не
// персонажа, и здесь им не место.
//
// Лист берётся у сервера (GET /characters/{id}): он и есть источник истины о
// персонаже — правило решает, что такое характеристика, клиент только рисует.
// Пока лист не приехал, показываем загрузку, а не пустоту: пустой лист и
// ещё-не-загруженный — разные вещи.
//
// Меры (здоровье, запас) — из вида хода: их правило помечает флагом surface,
// и они уже приходят с текущим состоянием.

export interface CharacterScreenProps {
    view: TurnView;
}

export const CharacterScreen: React.FC<CharacterScreenProps> = ({ view }) => {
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
                setError('Sign in to see your character.');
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

    const meters = (view.meters ?? []).filter((m) => m.surface);

    return (
        <ScrollView
            style={styles.root}
            contentContainerStyle={[styles.content, { paddingTop: insets.top + 16, paddingBottom: insets.bottom + 20 }]}
            showsVerticalScrollIndicator={false}
        >
            <Text theme={theme} variant="display" style={{ color: c.text }}>
                Character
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
                    {/* Портрет-плейсхолдер: настоящий арт — задача dnd#46.
                        Монограмма читается как «герой», а не как пустое место. */}
                    <View style={styles.head}>
                        <View
                            style={[
                                styles.portrait,
                                { backgroundColor: c.surfaceHighlight, borderColor: c.stroke ?? c.border },
                            ]}
                        >
                            <Text theme={theme} variant="display" style={{ color: c.accent }}>
                                {sheet.name.trim().slice(0, 1).toUpperCase()}
                            </Text>
                        </View>
                        <View style={styles.headText}>
                            <Text theme={theme} variant="title" style={{ color: c.text }}>
                                {sheet.name}
                            </Text>
                            {sheet.archetype ? (
                                <Text theme={theme} variant="mono" style={{ color: c.inkMuted ?? c.textSecondary }}>
                                    {sheet.archetype.toUpperCase()}
                                </Text>
                            ) : null}
                        </View>
                    </View>

                    {meters.length > 0 ? (
                        <View style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                            <Text theme={theme} variant="mono" style={[styles.cardLabel, { color: c.inkMuted }]}>
                                CONDITION
                            </Text>
                            {meters.map((m, i) => (
                                <View key={`${m.label}-${i}`} style={styles.meterRow}>
                                    <Text theme={theme} variant="body" style={{ color: c.text }}>
                                        {m.label}
                                    </Text>
                                    <Text theme={theme} variant="mono" style={{ color: c.inkMuted ?? c.textSecondary }}>
                                        {m.max !== undefined ? `${m.value}/${m.max}` : String(m.value)}
                                    </Text>
                                </View>
                            ))}
                        </View>
                    ) : null}

                    {sheet.stats.length > 0 ? (
                        <View style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                            <Text theme={theme} variant="mono" style={[styles.cardLabel, { color: c.inkMuted }]}>
                                ABILITIES
                            </Text>
                            <View style={styles.statGrid}>
                                {sheet.stats.map((s, i) => (
                                    <View
                                        key={`${s.label}-${i}`}
                                        style={[styles.stat, { borderColor: c.stroke ?? c.border }]}
                                    >
                                        <Text theme={theme} variant="mono" style={[styles.statLabel, { color: c.inkMuted }]}>
                                            {s.label.toUpperCase()}
                                        </Text>
                                        <Text theme={theme} variant="title" style={{ color: c.text }}>
                                            {s.value}
                                        </Text>
                                    </View>
                                ))}
                            </View>
                        </View>
                    ) : null}

                    {sheet.tags.length > 0 ? (
                        <View style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                            <Text theme={theme} variant="mono" style={[styles.cardLabel, { color: c.inkMuted }]}>
                                TRAITS
                            </Text>
                            <View style={styles.tagRow}>
                                {sheet.tags.map((t, i) => (
                                    <View
                                        key={`${t}-${i}`}
                                        style={[styles.tag, { borderColor: c.stroke ?? c.border }]}
                                    >
                                        <Text theme={theme} variant="mono" style={{ color: c.inkMuted ?? c.textSecondary }}>
                                            {t}
                                        </Text>
                                    </View>
                                ))}
                            </View>
                        </View>
                    ) : null}

                    <SheetCard sheet={sheet.sheet} />
                </>
            ) : null}
        </ScrollView>
    );
};

// SheetCard — сам лист, каким его отдал сервер.
//
// Клиент не знает, что внутри: у правила своя форма листа (характеристики
// пятерки, четыре признака порога), и читать её здесь — значит угадывать
// словарь правила. Поэтому лист показывается тем, чем приехал: пары
// «ключ — значение», названные так, как их назвало правило.
const SheetCard: React.FC<{ sheet?: unknown }> = ({ sheet }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const rows = sheetRows(sheet);
    if (rows.length === 0) return null;

    return (
        <View style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
            <Text theme={theme} variant="mono" style={[styles.cardLabel, { color: c.inkMuted }]}>
                SHEET
            </Text>
            {rows.map((r, i) => (
                <View key={`${r.key}-${i}`} style={styles.meterRow}>
                    <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                        {r.key}
                    </Text>
                    <Text theme={theme} variant="body" style={{ color: c.text }}>
                        {r.value}
                    </Text>
                </View>
            ))}
        </View>
    );
};

// sheetRows — плоские пары из листа.
//
// Лист — это объект с вложенными разделами (способности, спасброски,
// снаряжение). Клиент не знает имён разделов, поэтому и не различает их: он
// показывает то, что названо словами, и не строит из этого структуру.
function sheetRows(sheet: unknown): { key: string; value: string }[] {
    if (!sheet || typeof sheet !== 'object') return [];
    const out: { key: string; value: string }[] = [];

    const visit = (obj: unknown, prefix: string) => {
        if (!obj || typeof obj !== 'object') return;
        for (const [k, v] of Object.entries(obj as Record<string, unknown>)) {
            if (v === null || v === undefined) continue;
            if (Array.isArray(v)) {
                // Массив объектов (оружие, слоты) — показываем его одним
                // списком строк: поимённо клиент их не различает.
                if (v.length > 0) {
                    const rendered = v
                        .map((item) => (typeof item === 'object' && item !== null ? describeItem(item) : String(item)))
                        .filter(Boolean);
                    if (rendered.length > 0) {
                        out.push({ key: prefix ? `${prefix} ${k}` : k, value: rendered.join(', ') });
                    }
                }
                continue;
            }
            if (typeof v === 'object') {
                visit(v, prefix ? `${prefix} ${k}` : k);
                continue;
            }
            out.push({ key: prefix ? `${prefix} ${k}` : k, value: String(v) });
        }
    };

    visit(sheet, '');
    return out;
}

// describeItem — одна строка про объект листа: его главные поля, названные
// как есть. Ключи без читаемого значения пропускаются.
function describeItem(item: Record<string, unknown>): string {
    const parts: string[] = [];
    for (const [k, v] of Object.entries(item)) {
        if (v === null || v === undefined) continue;
        if (typeof v === 'object') continue;
        parts.push(`${k} ${String(v)}`);
    }
    return parts.join(' ');
}

const styles = StyleSheet.create({
    root: { flex: 1 },
    content: { paddingHorizontal: 16, gap: 12 },
    center: { paddingVertical: 32, alignItems: 'center' },
    head: { flexDirection: 'row', alignItems: 'center', gap: 14 },
    portrait: {
        width: 72,
        height: 72,
        borderRadius: 18,
        borderWidth: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
    headText: { flex: 1, gap: 2 },
    card: { borderWidth: 1, borderRadius: 18, padding: 14, gap: 8 },
    cardLabel: { fontSize: 9.5, letterSpacing: 1.4 },
    meterRow: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', gap: 12 },
    statGrid: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
    stat: {
        minWidth: 64,
        borderWidth: 1,
        borderRadius: 12,
        paddingVertical: 8,
        paddingHorizontal: 10,
        alignItems: 'center',
        gap: 2,
    },
    statLabel: { fontSize: 9, letterSpacing: 0.8 },
    tagRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
    tag: { borderWidth: 1, borderRadius: 999, paddingVertical: 4, paddingHorizontal: 10 },
});
