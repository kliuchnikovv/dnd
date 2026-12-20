import React from 'react';
import { Modal, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { Icon } from '../components/Icon';
import { TurnView } from '../turnview/types';
import { useCharacters } from '../state/characters';
import { useAuth } from '../state/useAuth';

export interface SidePanelDrawerProps {
    visible: boolean;
    onClose: () => void;
    view: TurnView;
    onExitSession?: () => void;
    onCreateCharacter?: () => void;
}

export const SidePanelDrawer: React.FC<SidePanelDrawerProps> = ({
    visible,
    onClose,
    view,
    onExitSession,
    onCreateCharacter,
}) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const participants = view.participants ?? [];
    const characters = useCharacters((s) => s.characters);
    const { logout } = useAuth();

    return (
        <Modal
            visible={visible}
            transparent
            animationType="fade"
            onRequestClose={onClose}
        >
            <View style={styles.backdrop}>
                <View
                    style={[
                        styles.drawer,
                        {
                            backgroundColor: c.background,
                            borderRightColor: c.stroke ?? c.border,
                            paddingTop: insets.top + 14,
                            paddingBottom: insets.bottom + 16,
                        },
                    ]}
                >
                    <ScrollView showsVerticalScrollIndicator={false} contentContainerStyle={styles.drawerContent}>
                        <View style={styles.section}>
                            <Text theme={theme} variant="mono" style={[styles.kicker, { color: c.inkFaint ?? c.textSecondary }]}>
                                NOW PLAYING
                            </Text>
                            <View style={[styles.nowPlaying, { backgroundColor: c.surfaceAlt, borderColor: c.accent }]}>
                                <View style={styles.nowHead}>
                                    <View
                                        style={[
                                            styles.liveDot,
                                            { backgroundColor: view.ended ? (c.inkFaint ?? c.textSecondary) : (c.moss ?? c.success ?? '#4ade80') },
                                        ]}
                                    />
                                    <Text theme={theme} variant="mono" style={[styles.liveText, { color: c.amberText ?? c.accent }]}>
                                        {view.ended ? 'ENDED' : 'LIVE'}
                                    </Text>
                                </View>
                                <Text theme={theme} variant="title" style={{ color: c.text }}>
                                    {view.scene.title}
                                </Text>
                                <Text theme={theme} variant="mono" style={[styles.meta, { color: c.inkMuted ?? c.textSecondary }]}>
                                    {view.scene.node}
                                </Text>
                            </View>
                        </View>

                        {(characters.length > 0 || onCreateCharacter) ? (
                            <View style={styles.section}>
                                <Text theme={theme} variant="mono" style={[styles.kicker, { color: c.inkFaint ?? c.textSecondary }]}>
                                    CHARACTERS
                                </Text>
                                <ScrollView
                                    horizontal
                                    showsHorizontalScrollIndicator={false}
                                    contentContainerStyle={styles.charScroller}
                                >
                                    {characters.map((ch) => (
                                        <View key={ch.id} style={styles.charTile}>
                                            <View style={[styles.charCircle, { backgroundColor: c.surfaceAlt, borderColor: c.stroke ?? c.border }]}>
                                                <Text theme={theme} variant="title" style={{ color: c.text }}>
                                                    {ch.name.slice(0, 1).toUpperCase()}
                                                </Text>
                                            </View>
                                            <Text theme={theme} variant="mono" numberOfLines={1} style={[styles.charName, { color: c.inkSecondary ?? c.text }]}>
                                                {ch.name}
                                            </Text>
                                        </View>
                                    ))}
                                    {onCreateCharacter ? (
                                        <Pressable
                                            onPress={() => {
                                                onClose();
                                                onCreateCharacter();
                                            }}
                                            style={styles.charTile}
                                            accessibilityLabel="Create character"
                                        >
                                            <View style={[styles.charCircle, styles.createCircle, { backgroundColor: c.surface, borderColor: c.accent }]}>
                                                <Text theme={theme} variant="title" style={{ color: c.accent }}>
                                                    +
                                                </Text>
                                            </View>
                                            <Text theme={theme} variant="mono" numberOfLines={1} style={[styles.charName, { color: c.accent }]}>
                                                Create
                                            </Text>
                                        </Pressable>
                                    ) : null}
                                </ScrollView>
                            </View>
                        ) : null}

                        <View style={styles.section}>
                            <Text theme={theme} variant="mono" style={[styles.kicker, { color: c.inkFaint ?? c.textSecondary }]}>
                                IN SCENE
                            </Text>
                            {participants.length === 0 ? (
                                <Text theme={theme} variant="body" style={[styles.emptyHint, { color: c.inkMuted ?? c.textSecondary }]}>
                                    No other characters in scene
                                </Text>
                            ) : (
                                participants.map((p) => (
                                    <View key={p.id} style={[styles.rowCard, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                                        <View style={[styles.avatar, { backgroundColor: p.disposition < 0 ? (c.blood ?? c.error ?? c.accent) : c.accent }]}>
                                            <Text theme={theme} variant="mono" style={[styles.avatarText, { color: c.background }]}>
                                                {p.name.slice(0, 1).toUpperCase()}
                                            </Text>
                                        </View>
                                        <Text theme={theme} variant="body" style={{ color: c.text, flex: 1 }}>
                                            {p.name}
                                        </Text>
                                    </View>
                                ))
                            )}
                        </View>
                    </ScrollView>

                    <View style={styles.actions}>
                        {onExitSession ? (
                            <Pressable
                                onPress={() => {
                                    onClose();
                                    onExitSession();
                                }}
                                style={[styles.actionBtn, { backgroundColor: c.surface, borderColor: c.stroke ?? c.border }]}
                            >
                                <Text theme={theme} variant="body" style={{ color: c.text }}>
                                    All Sessions / + New
                                </Text>
                            </Pressable>
                        ) : null}
                        <Pressable
                            onPress={() => {
                                onClose();
                                void logout?.();
                            }}
                            style={[styles.actionBtn, { backgroundColor: c.surface, borderColor: c.stroke ?? c.border }]}
                        >
                            <Text theme={theme} variant="body" style={{ color: c.inkMuted ?? c.textSecondary }}>
                                Sign Out
                            </Text>
                        </Pressable>
                    </View>
                </View>

                <Pressable style={styles.scrim} onPress={onClose} accessibilityLabel="Close menu">
                    <View
                        style={[
                            styles.closePill,
                            {
                                top: insets.top + 14,
                                backgroundColor: c.surfaceAlt,
                                borderColor: c.stroke ?? c.border,
                            },
                        ]}
                    >
                        <Icon name="close" size={18} color={c.text} />
                    </View>
                </Pressable>
            </View>
        </Modal>
    );
};

const styles = StyleSheet.create({
    backdrop: {
        flex: 1,
        flexDirection: 'row',
        backgroundColor: 'rgba(0,0,0,0.55)',
    },
    drawer: {
        width: 318,
        maxWidth: '82%',
        borderRightWidth: 1,
        paddingHorizontal: 16,
        justifyContent: 'space-between',
    },
    drawerContent: { gap: 18, paddingBottom: 16 },
    section: { gap: 8 },
    kicker: { fontSize: 10, letterSpacing: 1.2 },
    nowPlaying: {
        borderWidth: 1,
        borderRadius: 18,
        padding: 14,
        gap: 4,
    },
    nowHead: { flexDirection: 'row', alignItems: 'center', gap: 6 },
    liveDot: { width: 7, height: 7, borderRadius: 999 },
    liveText: { fontSize: 10, letterSpacing: 1 },
    meta: { fontSize: 11 },
    charScroller: { gap: 12, paddingVertical: 2 },
    charTile: { width: 64, alignItems: 'center', gap: 5 },
    charCircle: {
        width: 56,
        height: 56,
        borderRadius: 999,
        borderWidth: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
    createCircle: { borderStyle: 'dashed' },
    charName: { fontSize: 11, textAlign: 'center' },
    emptyHint: { fontSize: 13 },
    rowCard: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 10,
        borderWidth: 1,
        borderRadius: 999,
        paddingVertical: 7,
        paddingHorizontal: 10,
    },
    avatar: {
        width: 26,
        height: 26,
        borderRadius: 999,
        alignItems: 'center',
        justifyContent: 'center',
    },
    avatarText: { fontSize: 11 },
    actions: { gap: 8, paddingTop: 10 },
    actionBtn: {
        borderWidth: 1,
        borderRadius: 999,
        paddingVertical: 10,
        paddingHorizontal: 14,
        alignItems: 'center',
    },
    scrim: { flex: 1 },
    closePill: {
        position: 'absolute',
        right: 16,
        width: 38,
        height: 38,
        borderRadius: 999,
        borderWidth: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
});
