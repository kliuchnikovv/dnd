import React, { useCallback, useEffect, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Button, Chip, Spinner, Text } from '@genie/ds';
import { useTheme } from '../../theme/ThemeContext';
import { useAuth } from '../../state/useAuth';
import { secureTokenStore } from '../../auth/tokenStore';
import { listSessions, createSession } from '../../net/sessionsClient';
import { listCases, CaseSummary } from '../../net/cases';
import { CharacterRecord, useCharacters } from '../../state/characters';
import { toSessionRows, SessionRow } from './sessionSelect';
import { SessionKind, sessionKindOf, kindForResumedSession } from './sessionKind';

// SessionPick — target opened by App.tsx after picking or starting a session.
export type SessionPick = { chatId: string; kind: SessionKind; characterId?: string | null };

export interface SessionSelectScreenProps {
    onPick: (p: SessionPick) => void;
    onCreateCharacter?: () => void;
    initialCharacterId?: string | null;
}

export const SessionSelectScreen: React.FC<SessionSelectScreenProps> = ({
    onPick,
    onCreateCharacter,
    initialCharacterId,
}) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const { status, logout } = useAuth();
    const characters = useCharacters((s) => s.characters);

    const [rows, setRows] = useState<SessionRow[]>([]);
    const [cases, setCases] = useState<CaseSummary[]>([]);
    const [loading, setLoading] = useState(true);
    const [pickedCharacter, setPickedCharacter] = useState<CharacterRecord | null>(null);
    const [pickedCase, setPickedCase] = useState<CaseSummary | null>(null);
    const [creating, setCreating] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const getToken = useCallback(async (): Promise<string | null> => {
        const t = await secureTokenStore.load();
        return t ? t.accessToken : null;
    }, []);

    const load = useCallback(async () => {
        setLoading(true);
        setError(null);
        try {
            const token = await getToken();
            if (!token) {
                setRows([]);
                setCases([]);
                return;
            }
            const [sessions, caseList] = await Promise.all([
                listSessions(token),
                listCases(token),
                useCharacters.getState().fetchFromServer(token),
            ]);
            setRows(toSessionRows(sessions, Math.floor(Date.now() / 1000)));
            setCases(caseList);
        } catch (e) {
            setError((e as Error).message);
        } finally {
            setLoading(false);
        }
    }, [getToken]);

    useEffect(() => {
        if (status === 'signedIn') {
            void load();
        } else {
            setLoading(false);
        }
    }, [status, load]);

    useEffect(() => {
        if (!initialCharacterId) return;
        const found = characters.find((ch) => ch.id === initialCharacterId);
        if (found && pickedCharacter?.id !== found.id) {
            setPickedCharacter(found);
            setPickedCase(null);
        }
    }, [initialCharacterId, characters, pickedCharacter?.id]);

    // Отладка на симуляторе: с флагом dev-входа открываем первую сессию сразу,
    // без тапа по списку (тап в headless-симуляторе недоступен).
    useEffect(() => {
        if (process.env.EXPO_PUBLIC_DEV_LOGIN !== '1') return;
        if (rows.length === 0) return;
        const first = rows[0];
        onPick({ chatId: first.chatId, kind: kindForResumedSession(first.caseId, cases) });
    }, [rows, cases, onPick]);
    // Совместимые дела — только те, чья система правил совпадает с ruleset'ом
    // выбранного персонажа. Несовместимые просто не показываем: список и так
    // короткий, а "серый недоступный пункт" не добавляет ценности здесь.
    const compatibleCases = pickedCharacter ? cases.filter((cs) => cs.rules === pickedCharacter.ruleset) : [];

    const pickCharacter = useCallback((ch: CharacterRecord) => {
        setPickedCharacter(ch);
        setPickedCase(null);
    }, []);

    const onStart = useCallback(async () => {
        if (!pickedCharacter || !pickedCase) return;
        const token = await getToken();
        if (!token) {
            setError('Session expired — please sign in again');
            return;
        }
        setCreating(true);
        setError(null);
        try {
            const { chatId } = await createSession(token, pickedCase.id, pickedCharacter.id);
            onPick({ chatId, kind: sessionKindOf(pickedCase), characterId: pickedCharacter.id });
        } catch (e) {
            setError((e as Error).message);
        } finally {
            setCreating(false);
        }
    }, [getToken, onPick, pickedCase, pickedCharacter]);

    return (
        <View
            style={[
                styles.root,
                {
                    backgroundColor: c.background,
                    paddingTop: insets.top + 18,
                    paddingBottom: insets.bottom + 18,
                },
            ]}
        >
            <View style={styles.headerRow}>
                <View style={styles.headerText}>
                    <Text theme={theme} variant="display" style={{ color: c.text }}>
                        Sessions
                    </Text>
                    <Text theme={theme} variant="caption" style={{ color: c.inkMuted ?? c.textSecondary }}>
                        Continue a campaign or start a new one
                    </Text>
                </View>
                <Pressable
                    onPress={() => void logout?.()}
                    hitSlop={8}
                    accessibilityLabel="Sign out"
                    style={[
                        styles.pillBtn,
                        { backgroundColor: c.surface, borderColor: c.stroke ?? c.border },
                    ]}
                >
                    <Text theme={theme} variant="mono" style={[styles.pillText, { color: c.inkMuted ?? c.textSecondary }]}>
                        Sign out
                    </Text>
                </Pressable>
            </View>

            {loading ? (
                <View style={styles.center}>
                    <Spinner theme={theme} size="lg" />
                </View>
            ) : (
                <ScrollView
                    style={styles.list}
                    contentContainerStyle={styles.scrollContent}
                    showsVerticalScrollIndicator={false}
                >
                    {rows.length > 0 ? (
                        <View style={styles.section}>
                            <Text theme={theme} variant="mono" style={[styles.stepLabel, { color: c.inkMuted ?? c.textSecondary }]}>
                                CONTINUE
                            </Text>
                            {rows.map((row) => {
                                const caseMeta = cases.find((cs) => cs.id === row.caseId);
                                const title = caseMeta?.name ?? row.caseId;
                                return (
                                    <Pressable
                                        key={row.chatId}
                                        onPress={() => onPick({ chatId: row.chatId, kind: kindForResumedSession(row.caseId, cases) })}
                                        style={({ pressed }) => [
                                            styles.card,
                                            {
                                                backgroundColor: pressed ? c.surfaceHighlight : c.surface,
                                                borderColor: c.hairline ?? c.border,
                                            },
                                        ]}
                                    >
                                        <View style={styles.sessionRow}>
                                            <View style={styles.sessionLeft}>
                                                <View style={[styles.liveDot, { backgroundColor: c.moss ?? c.success ?? '#4ade80' }]} />
                                                <Text theme={theme} variant="title" style={{ color: c.text, flexShrink: 1 }}>
                                                    {title}
                                                </Text>
                                            </View>
                                            <Text theme={theme} variant="mono" style={[styles.metaText, { color: c.inkFaint ?? c.textSecondary }]}>
                                                {row.subtitle}
                                            </Text>
                                        </View>
                                    </Pressable>
                                );
                            })}
                        </View>
                    ) : null}

                    <View style={styles.section}>
                        <Text theme={theme} variant="title" style={{ color: c.text }}>
                            New Session
                        </Text>

                        <View style={styles.stepHeader}>
                            <Text theme={theme} variant="mono" style={[styles.stepLabel, { color: c.inkMuted ?? c.textSecondary }]}>
                                WHO IS GOING?
                            </Text>
                            {onCreateCharacter ? (
                                <Pressable
                                    onPress={onCreateCharacter}
                                    hitSlop={8}
                                    accessibilityLabel="New character"
                                    style={[
                                        styles.pillBtn,
                                        { backgroundColor: c.surfaceAlt, borderColor: c.accent },
                                    ]}
                                >
                                    <Text theme={theme} variant="mono" style={[styles.pillText, { color: c.accent }]}>
                                        + New Character
                                    </Text>
                                </Pressable>
                            ) : null}
                        </View>

                        {characters.length === 0 ? (
                            <View style={[styles.emptyCard, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                                <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                                    No characters yet. Create a character to begin.
                                </Text>
                                {onCreateCharacter ? (
                                    <Button
                                        theme={theme}
                                        label="Create Character"
                                        variant="secondary"
                                        size="md"
                                        fullWidth
                                        onPress={onCreateCharacter}
                                    />
                                ) : null}
                            </View>
                        ) : (
                            characters.map((ch) => {
                                const selected = pickedCharacter?.id === ch.id;
                                return (
                                    <Pressable
                                        key={ch.id}
                                        onPress={() => pickCharacter(ch)}
                                        style={({ pressed }) => [
                                            styles.card,
                                            {
                                                backgroundColor: selected
                                                    ? c.surfaceHighlight
                                                    : pressed
                                                      ? c.surfaceAlt
                                                      : c.surface,
                                                borderColor: selected ? c.accent : (c.hairline ?? c.border),
                                            },
                                        ]}
                                    >
                                        <View style={styles.charRow}>
                                            <View style={[styles.avatar, { backgroundColor: selected ? c.accent : c.surfaceAlt }]}>
                                                <Text
                                                    theme={theme}
                                                    variant="mono"
                                                    style={[
                                                        styles.avatarText,
                                                        { color: selected ? c.background : c.text },
                                                    ]}
                                                >
                                                    {ch.name.slice(0, 1).toUpperCase()}
                                                </Text>
                                            </View>
                                            <Text theme={theme} variant="title" style={{ color: c.text, flex: 1 }}>
                                                {ch.name}
                                            </Text>
                                            <Chip theme={theme} label={ch.ruleset} size="sm" />
                                        </View>
                                    </Pressable>
                                );
                            })
                        )}

                        {pickedCharacter ? (
                            <View style={styles.subSection}>
                                <Text theme={theme} variant="mono" style={[styles.stepLabel, { color: c.inkMuted ?? c.textSecondary }]}>
                                    CHOOSE ADVENTURE
                                </Text>
                                {compatibleCases.length === 0 ? (
                                    <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                                        No adventures available for “{pickedCharacter.ruleset}”.
                                    </Text>
                                ) : (
                                    compatibleCases.map((cs) => {
                                        const selected = pickedCase?.id === cs.id;
                                        return (
                                            <Pressable
                                                key={cs.id}
                                                onPress={() => setPickedCase(cs)}
                                                style={({ pressed }) => [
                                                    styles.card,
                                                    {
                                                        backgroundColor: selected
                                                            ? c.surfaceHighlight
                                                            : pressed
                                                              ? c.surfaceAlt
                                                              : c.surface,
                                                        borderColor: selected ? c.accent : (c.hairline ?? c.border),
                                                    },
                                                ]}
                                            >
                                                <Text theme={theme} variant="title" style={{ color: c.text }}>
                                                    {cs.name}
                                                </Text>
                                                {cs.blurb ? (
                                                    <Text theme={theme} variant="body" style={[styles.blurb, { color: c.inkSecondary ?? c.textSecondary }]}>
                                                        {cs.blurb}
                                                    </Text>
                                                ) : null}
                                            </Pressable>
                                        );
                                    })
                                )}
                            </View>
                        ) : null}
                    </View>
                </ScrollView>
            )}

            {error ? (
                <Text theme={theme} variant="caption" tone="error" style={styles.error}>
                    {error}
                </Text>
            ) : null}

            <Button
                theme={theme}
                label="Start Session"
                variant="primary"
                size="lg"
                fullWidth
                loading={creating}
                disabled={!pickedCharacter || !pickedCase}
                onPress={onStart}
            />
        </View>
    );
};

const styles = StyleSheet.create({
    root: {
        flex: 1,
        paddingHorizontal: 20,
        gap: 14,
    },
    headerRow: {
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 12,
    },
    headerText: {
        flex: 1,
        gap: 2,
    },
    pillBtn: {
        borderWidth: 1,
        borderRadius: 999,
        paddingVertical: 7,
        paddingHorizontal: 13,
    },
    pillText: {
        fontSize: 11,
        letterSpacing: 0.3,
    },
    center: {
        flex: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
    list: {
        flex: 1,
    },
    scrollContent: {
        gap: 18,
        paddingBottom: 12,
    },
    section: {
        gap: 10,
    },
    subSection: {
        gap: 10,
        marginTop: 6,
    },
    stepHeader: {
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 10,
    },
    stepLabel: {
        fontSize: 10,
        letterSpacing: 1.2,
    },
    card: {
        borderWidth: 1,
        borderRadius: 18,
        paddingVertical: 13,
        paddingHorizontal: 15,
        gap: 4,
    },
    emptyCard: {
        borderWidth: 1,
        borderRadius: 18,
        padding: 16,
        gap: 12,
    },
    sessionRow: {
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 10,
    },
    sessionLeft: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 9,
        flex: 1,
    },
    liveDot: {
        width: 8,
        height: 8,
        borderRadius: 999,
    },
    metaText: {
        fontSize: 11,
    },
    charRow: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 12,
    },
    avatar: {
        width: 34,
        height: 34,
        borderRadius: 999,
        alignItems: 'center',
        justifyContent: 'center',
    },
    avatarText: {
        fontSize: 13,
    },
    blurb: {
        fontSize: 13,
        lineHeight: 18,
    },
    error: {
        textAlign: 'center',
    },
});
