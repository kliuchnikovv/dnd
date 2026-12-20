import React, { useMemo, useRef, useState } from 'react';
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { Icon } from '../components/Icon';
import { OptionsRail, Composer } from '../components/turnview';
import { Feed, turnViewToFeedItems } from '../components/feed';
import { FloatingDock } from '../navigation/FloatingDock';
import { SidePanelDrawer } from '../navigation/SidePanelDrawer';
import { useAppStore } from '../state/store';
import { TurnView, Who } from '../turnview/types';
import { Intent } from '../turnview/intents';

// CaseChatScreen — primary session chat screen (Main.dc.html):
//   1. Session header: menu button (drawer), scene title & status
//   2. Active-assets strip: active map, party, enemy group, objective progress, surface meters
//   3. Chat feed: GM / NPC / player / roll bubbles
//   4. Quick-action chips (OptionsRail) + pill composer
//   5. Floating pill bottom dock (in-flow above home indicator)
//
// The feed itself is a list of {side, kind} items, each drawn by its own
// renderer (components/feed) — the single extension point for the Master.

export interface CaseChatScreenProps {
    view: TurnView;
    onIntent: (i: Intent) => void;
    onOpenDrawer?: () => void;
    onOpenMap?: () => void;
    onOpenObjective?: () => void;
    onSelectParticipant?: (who: Who) => void;
    onExitSession?: () => void;
    onCreateCharacter?: () => void;
    dock?: React.ReactNode;
    showDock?: boolean;
}

function objectiveProgress(view: TurnView): string | null {
    const sections = view.objective?.sections;
    if (!sections || sections.length === 0) return null;
    let total = 0;
    let filled = 0;
    for (const s of sections) {
        for (const slot of s.slots ?? []) {
            total += 1;
            if (slot.filled) filled += 1;
        }
    }
    if (total > 0) return `${filled}/${total}`;
    const itemsCount = sections.reduce((acc, s) => acc + (s.items?.length ?? 0), 0);
    return itemsCount > 0 ? `${itemsCount}` : null;
}

export const CaseChatScreen: React.FC<CaseChatScreenProps> = ({
    view,
    onIntent,
    onOpenDrawer,
    onOpenMap,
    onOpenObjective,
    onSelectParticipant,
    onExitSession,
    onCreateCharacter,
    dock,
    showDock = true,
}) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const scrollRef = useRef<ScrollView>(null);
    const [drawerOpen, setDrawerOpen] = useState(false);

    const tab = useAppStore((s) => s.tab);
    const setTab = useAppStore((s) => s.setTab);

    const participants = view.participants ?? [];
    const allies = participants.filter((w) => w.disposition >= 0);
    const hostiles = participants.filter((w) => w.disposition < 0);
    const surfaceMeters = (view.meters ?? []).filter((m) => m.surface);
    const objProgress = objectiveProgress(view);
    const hasAssets =
        Boolean(view.map) ||
        allies.length > 0 ||
        hostiles.length > 0 ||
        Boolean(view.objective) ||
        surfaceMeters.length > 0;

    const handleOpenDrawer = () => {
        if (onOpenDrawer) {
            onOpenDrawer();
        } else {
            setDrawerOpen(true);
        }
    };

    const reachableCount = view.map?.nodes?.filter((n) => n.reachable).length ?? 0;

    // В виджете отладки не автоскроллим к низу — так видна вся лента сверху.
    const autoScroll = process.env.EXPO_PUBLIC_DEV_LOGIN !== '1';

    // Вид хода → элементы ленты. Протокол не меняется: адаптер раскладывает блоки прозы.
    const items = useMemo(() => turnViewToFeedItems(view), [view]);

    return (
        <KeyboardAvoidingView
            style={[styles.root, { backgroundColor: c.background }]}
            behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        >
            {/* 1. Session header */}
            <View
                style={[
                    styles.header,
                    {
                        paddingTop: insets.top + 8,
                        borderBottomColor: c.hairline ?? c.border,
                        backgroundColor: c.background,
                    },
                ]}
            >
                <Pressable
                    onPress={handleOpenDrawer}
                    hitSlop={8}
                    accessibilityLabel="Open menu"
                    style={[
                        styles.iconPill,
                        { backgroundColor: c.surface, borderColor: c.stroke ?? c.border },
                    ]}
                >
                    <Icon name="menu" size={18} color={c.text} />
                </Pressable>

                <View style={styles.headerCenter}>
                    <Text theme={theme} variant="title" numberOfLines={1} style={{ color: c.text }}>
                        {view.scene.title}
                    </Text>
                    <View style={styles.statusRow}>
                        <View
                            style={[
                                styles.liveDot,
                                { backgroundColor: view.ended ? (c.inkFaint ?? c.textSecondary) : (c.moss ?? c.success ?? '#4ade80') },
                            ]}
                        />
                        <Text theme={theme} variant="mono" numberOfLines={1} style={[styles.statusText, { color: c.inkMuted ?? c.textSecondary }]}>
                            {view.ended ? 'ENDED' : view.scene.node}
                        </Text>
                    </View>
                </View>

                <View style={styles.headerSpacer} />
            </View>

            {/* 2. Active-assets strip */}
            {hasAssets ? (
                <View style={[styles.stripWrap, { borderBottomColor: c.hairline ?? c.border }]}>
                    <ScrollView
                        horizontal
                        showsHorizontalScrollIndicator={false}
                        contentContainerStyle={styles.strip}
                        accessibilityLabel="Active scene assets"
                    >
                        {view.map ? (
                            <Pressable
                                onPress={onOpenMap}
                                style={[styles.assetChip, { backgroundColor: c.surface, borderColor: c.stroke ?? c.border }]}
                            >
                                <Icon name="map" size={13} color={c.accent} />
                                <Text theme={theme} variant="mono" style={[styles.assetText, { color: c.text }]}>
                                    {reachableCount > 0 ? `Map · ${reachableCount}` : 'Map'}
                                </Text>
                            </Pressable>
                        ) : null}

                        {allies.map((w) => (
                            <Pressable
                                key={w.id}
                                onPress={() => onSelectParticipant?.(w)}
                                style={[styles.assetChip, { backgroundColor: c.surface, borderColor: c.stroke ?? c.border }]}
                            >
                                <View style={[styles.miniAvatar, { backgroundColor: c.accent }]}>
                                    <Text theme={theme} variant="mono" style={[styles.miniAvatarText, { color: c.background }]}>
                                        {w.name.slice(0, 1).toUpperCase()}
                                    </Text>
                                </View>
                                <Text theme={theme} variant="mono" style={[styles.assetText, { color: c.text }]}>
                                    {w.name}
                                </Text>
                            </Pressable>
                        ))}

                        {hostiles.length > 0 ? (
                            <Pressable
                                onPress={() => onSelectParticipant?.(hostiles[0])}
                                style={[
                                    styles.assetChip,
                                    {
                                        backgroundColor: c.amberFill ?? c.surfaceHighlight,
                                        borderColor: c.blood ?? c.error ?? c.accent,
                                    },
                                ]}
                            >
                                <View style={[styles.hostileDot, { backgroundColor: c.blood ?? c.error ?? c.accent }]} />
                                <Text theme={theme} variant="mono" style={[styles.assetText, { color: c.text }]}>
                                    {hostiles.length > 1 ? `${hostiles.length} × ${hostiles[0].name}` : hostiles[0].name}
                                </Text>
                            </Pressable>
                        ) : null}

                        {view.objective ? (
                            <Pressable
                                onPress={onOpenObjective}
                                style={[styles.assetChip, { backgroundColor: c.surface, borderColor: c.stroke ?? c.border }]}
                            >
                                <Icon name="document" size={13} color={c.amberText ?? c.accent} />
                                <Text theme={theme} variant="mono" style={[styles.assetText, { color: c.text }]}>
                                    {objProgress ? `${view.objective.title} · ${objProgress}` : view.objective.title}
                                </Text>
                            </Pressable>
                        ) : null}

                        {surfaceMeters.map((m, i) => (
                            <View
                                key={`${m.kind}-${i}`}
                                style={[styles.assetChip, { backgroundColor: c.surfaceAlt, borderColor: c.hairline ?? c.border }]}
                            >
                                <Text theme={theme} variant="mono" style={[styles.assetText, { color: c.inkMuted ?? c.textSecondary }]}>
                                    {m.max !== undefined ? `${m.label} ${m.value}/${m.max}` : `${m.label} ${m.value}`}
                                </Text>
                            </View>
                        ))}
                    </ScrollView>
                </View>
            ) : null}

            {/* 3. Chat feed */}
            <ScrollView
                ref={scrollRef}
                style={styles.feed}
                contentContainerStyle={styles.thread}
                showsVerticalScrollIndicator={false}
                onContentSizeChange={() => {
                    if (autoScroll) scrollRef.current?.scrollToEnd({ animated: true });
                }}
            >
                <Feed items={items} onOpenMap={onOpenMap} />
                {view.ended ? (
                    <View style={[styles.endingCard, { backgroundColor: c.surfaceAlt, borderColor: c.accent }]}>
                        <Text theme={theme} variant="mono" style={[styles.endingKicker, { color: c.accent }]}>
                            ENDING · {view.ended.kind.toUpperCase()}
                        </Text>
                        {view.ended.text ? (
                            <Text theme={theme} variant="body" style={{ color: c.text }}>
                                {view.ended.text}
                            </Text>
                        ) : null}
                    </View>
                ) : null}
            </ScrollView>

            {/* 4. Quick-action chips + pill composer */}
            <View
                style={[
                    styles.composerDock,
                    {
                        backgroundColor: c.background,
                        borderTopColor: c.hairline ?? c.border,
                    },
                ]}
            >
                <OptionsRail options={view.options} onIntent={onIntent} layout="rail" />
                <Composer onIntent={onIntent} />
            </View>

            {/* 5. Floating pill bottom dock */}
            {dock ?? (showDock ? <FloatingDock active={tab} onSelect={setTab} inFlow /> : null)}

            {/* 6. Built-in side-panel drawer when parent does not override */}
            {!onOpenDrawer ? (
                <SidePanelDrawer
                    visible={drawerOpen}
                    onClose={() => setDrawerOpen(false)}
                    view={view}
                    onExitSession={onExitSession}
                    onCreateCharacter={onCreateCharacter}
                />
            ) : null}
        </KeyboardAvoidingView>
    );
};

const styles = StyleSheet.create({
    root: { flex: 1 },
    header: {
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
        paddingHorizontal: 16,
        paddingBottom: 10,
        borderBottomWidth: 1,
        gap: 10,
    },
    iconPill: {
        width: 38,
        height: 38,
        borderRadius: 999,
        borderWidth: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
    headerCenter: {
        flex: 1,
        alignItems: 'center',
        gap: 2,
    },
    statusRow: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 5,
    },
    liveDot: {
        width: 6,
        height: 6,
        borderRadius: 999,
    },
    statusText: {
        fontSize: 10,
        letterSpacing: 0.6,
    },
    headerSpacer: {
        width: 38,
    },
    stripWrap: {
        borderBottomWidth: 1,
    },
    strip: {
        paddingHorizontal: 16,
        paddingVertical: 8,
        gap: 8,
        alignItems: 'center',
    },
    assetChip: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 6,
        borderWidth: 1,
        borderRadius: 999,
        paddingVertical: 5,
        paddingHorizontal: 10,
    },
    assetText: {
        fontSize: 11,
    },
    miniAvatar: {
        width: 18,
        height: 18,
        borderRadius: 999,
        alignItems: 'center',
        justifyContent: 'center',
    },
    miniAvatarText: {
        fontSize: 9,
    },
    hostileDot: {
        width: 7,
        height: 7,
        borderRadius: 999,
    },
    feed: { flex: 1 },
    thread: {
        paddingHorizontal: 16,
        paddingTop: 14,
        paddingBottom: 16,
        gap: 10,
    },
    endingCard: {
        borderWidth: 1,
        borderRadius: 18,
        padding: 14,
        gap: 6,
        marginTop: 6,
    },
    endingKicker: {
        fontSize: 10,
        letterSpacing: 1,
    },
    composerDock: {
        paddingHorizontal: 16,
        paddingTop: 8,
        paddingBottom: 6,
        borderTopWidth: 1,
        gap: 8,
    },
});
