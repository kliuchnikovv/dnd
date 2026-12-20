import React from 'react';
import { ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { FloatingDock } from './FloatingDock';
import { useAppStore } from '../state/store';
import { useTurnView } from '../state/useTurnView';
import { SessionScreen } from '../screens/SessionScreen';
import { DossierScreen } from '../screens/DossierScreen';
import { TurnView } from '../turnview/types';

// AppShell — root in-session container: Session (CaseChatScreen) · Character · Journal · Party.
export const AppShell: React.FC<{
    onExitSession?: () => void;
    onCreateCharacter?: () => void;
}> = ({ onExitSession, onCreateCharacter }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const tab = useAppStore((s) => s.tab);
    const setTab = useAppStore((s) => s.setTab);
    const source = useAppStore((s) => s.source);
    const { view, send } = useTurnView(source);

    return (
        <View style={[styles.root, { backgroundColor: c.background }]}>
            {tab === 'session' ? (
                <SessionScreen
                    onExitSession={onExitSession}
                    onCreateCharacter={onCreateCharacter}
                />
            ) : null}

            {tab === 'character' ? (
                <View style={styles.root}>
                    <DossierScreen view={view} onIntent={send} />
                    <FloatingDock active={tab} onSelect={setTab} inFlow />
                </View>
            ) : null}

            {tab === 'journal' ? (
                <View style={styles.root}>
                    <JournalPlaceholder view={view} />
                    <FloatingDock active={tab} onSelect={setTab} inFlow />
                </View>
            ) : null}

            {tab === 'party' ? (
                <View style={styles.root}>
                    <PartyPlaceholder view={view} />
                    <FloatingDock active={tab} onSelect={setTab} inFlow />
                </View>
            ) : null}
        </View>
    );
};

const JournalPlaceholder: React.FC<{ view: TurnView }> = ({ view }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const narration = view.narration ?? [];
    const recent = narration.filter((b) => b.text.trim().length > 0).slice(-6);

    return (
        <ScrollView
            style={styles.root}
            contentContainerStyle={[styles.tabContent, { paddingTop: insets.top + 16 }]}
        >
            <Text theme={theme} variant="display" style={{ color: c.text }}>
                Journal
            </Text>

            <View style={[styles.card, { backgroundColor: c.surfaceAlt, borderColor: c.hairline ?? c.border }]}>
                <Text theme={theme} variant="mono" style={[styles.meta, { color: c.accent }]}>
                    CURRENT SCENE
                </Text>
                <Text theme={theme} variant="title" style={{ color: c.text }}>
                    {view.scene.title}
                </Text>
                <Text theme={theme} variant="mono" style={[styles.meta, { color: c.inkFaint ?? c.textSecondary }]}>
                    {view.scene.node}
                </Text>
            </View>

            {view.objective ? (
                <View style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                    <Text theme={theme} variant="mono" style={[styles.meta, { color: c.inkFaint ?? c.textSecondary }]}>
                        OBJECTIVE
                    </Text>
                    <Text theme={theme} variant="title" style={{ color: c.text }}>
                        {view.objective.title}
                    </Text>
                    {(view.objective.sections ?? []).flatMap((s) => s.items ?? []).map((item) => (
                        <Text key={item.id} theme={theme} variant="body" style={{ color: c.inkSecondary ?? c.text }}>
                            • {item.label}
                        </Text>
                    ))}
                </View>
            ) : null}

            {recent.length === 0 ? (
                <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                    No chronicle entries yet — your story will unfold here.
                </Text>
            ) : (
                recent.map((b, i) => (
                    <View key={i} style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                        <Text theme={theme} variant="mono" style={[styles.meta, { color: c.inkFaint ?? c.textSecondary }]}>
                            {b.speaker ? b.speaker.name.toUpperCase() : b.kind.toUpperCase()}
                        </Text>
                        <Text theme={theme} variant="body" style={{ color: c.inkSecondary ?? c.text }}>
                            {b.text}
                        </Text>
                    </View>
                ))
            )}
        </ScrollView>
    );
};

const PartyPlaceholder: React.FC<{ view: TurnView }> = ({ view }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const participants = view.participants ?? [];

    return (
        <ScrollView
            style={styles.root}
            contentContainerStyle={[styles.tabContent, { paddingTop: insets.top + 16 }]}
        >
            <Text theme={theme} variant="display" style={{ color: c.text }}>
                Party
            </Text>
            {participants.length === 0 ? (
                <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                    No companions or NPCs in this scene yet.
                </Text>
            ) : (
                participants.map((p) => (
                    <View key={p.id} style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                        <Text theme={theme} variant="title" style={{ color: c.text }}>
                            {p.name}
                        </Text>
                    </View>
                ))
            )}
        </ScrollView>
    );
};

const styles = StyleSheet.create({
    root: { flex: 1 },
    tabContent: { paddingHorizontal: 16, paddingBottom: 20, gap: 12 },
    card: { borderWidth: 1, borderRadius: 18, padding: 14, gap: 4 },
    meta: { fontSize: 10, letterSpacing: 0.6 },
});
