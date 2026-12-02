import React, { useState } from 'react';
import { Modal, Pressable, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { Icon } from '../components/Icon';
import { FloatingDock } from './FloatingDock';
import { useAppStore } from '../state/store';
import { HubScreen } from '../screens/HubScreen';
import { WorldFeedScreen } from '../screens/WorldFeedScreen';
import { SessionScreen } from '../screens/SessionScreen';
import { CharacterCreateScreen } from '../screens/CharacterCreateScreen';
import { ProfileScreen } from '../screens/auth/ProfileScreen';
import { MasterChatScreen } from '../screens/MasterChatScreen';
import { secureTokenStore } from '../auth/tokenStore';
import { authStore } from '../state/useAuth';

const REFRESH_MARGIN_MS = 60_000;
async function getToken(): Promise<string> {
    const t = await secureTokenStore.load();
    if (!t) throw new Error('нет токена');
    if (t.expiresAt * 1000 - Date.now() < REFRESH_MARGIN_MS) {
        await authStore.getState().refresh();
        const nt = await secureTokenStore.load();
        if (!nt) throw new Error('рефреш не дал токена');
        return nt.accessToken;
    }
    return t.accessToken;
}
function onAuthLost(): void { void authStore.getState().logout(); }

// AppShell — the shell: FloatingDock (12a) plus tab routing. In a session ("Case") the
// dock yields the screen (immersive) and the exit gets a mini-handle on top — so the
// session composer does not fight the dock.
export const AppShell: React.FC = () => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const tab = useAppStore((s) => s.tab);
    const setTab = useAppStore((s) => s.setTab);
    const chatId = useAppStore((s) => s.chatId);
    const [masterOpen, setMasterOpen] = useState(false);

    const inSession = tab === 'case';

    return (
        <View style={[styles.root, { backgroundColor: c.background }]}>
            {tab === 'home' ? <HubScreen /> : null}
            {tab === 'world' ? <WorldFeedScreen /> : null}
            {tab === 'case' ? <SessionScreen /> : null}
            {tab === 'hero' ? <CharacterCreateScreen /> : null}
            {tab === 'more' ? <MoreScreen /> : null}

            {inSession ? (
                <>
                    <Pressable
                        onPress={() => setTab('home')}
                        hitSlop={10}
                        style={[styles.exit, { top: insets.top + 8, backgroundColor: c.surfaceAlt, borderColor: c.stroke ?? c.border }]}
                        accessibilityLabel="Exit the case"
                    >
                        <Icon name="back" size={16} color={c.inkMuted ?? c.textSecondary} />
                        <Text theme={theme} variant="mono" style={[styles.exitText, { color: c.inkMuted }]}>
                            EXIT
                        </Text>
                    </Pressable>
                    {chatId ? (
                        <Pressable
                            onPress={() => setMasterOpen(true)}
                            hitSlop={10}
                            style={[styles.masterBtn, { top: insets.top + 8, backgroundColor: c.surfaceAlt, borderColor: c.stroke ?? c.border }]}
                            accessibilityLabel="Открыть чат с Мастером"
                        >
                            <Text theme={theme} variant="mono" style={[styles.exitText, { color: c.inkMuted }]}>
                                GM
                            </Text>
                        </Pressable>
                    ) : null}
                </>
            ) : (
                <FloatingDock active={tab} onSelect={setTab} />
            )}

            {chatId ? (
                <Modal
                    visible={masterOpen}
                    animationType="slide"
                    presentationStyle="fullScreen"
                    onRequestClose={() => setMasterOpen(false)}
                >
                    <MasterChatScreen
                        chatId={chatId}
                        getToken={getToken}
                        onAuthLost={onAuthLost}
                        onClose={() => setMasterOpen(false)}
                    />
                </Modal>
            ) : null}
        </View>
    );
};

const MoreScreen: React.FC = () => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    return (
        <View style={[styles.more, { backgroundColor: c.background, paddingTop: insets.top + 24 }]}>
            <Text theme={theme} variant="display" style={{ color: c.text }}>
                More
            </Text>
            <Text theme={theme} variant="body" style={{ color: c.inkMuted }}>
                Settings, theme, subscription — the boring part of the next session.
            </Text>
            <ProfileScreen />
        </View>
    );
};

const styles = StyleSheet.create({
    root: { flex: 1 },
    exit: {
        position: 'absolute',
        left: 16,
        flexDirection: 'row',
        alignItems: 'center',
        gap: 4,
        borderWidth: 1,
        borderRadius: 999,
        paddingVertical: 6,
        paddingHorizontal: 12,
    },
    masterBtn: {
        position: 'absolute',
        right: 16,
        flexDirection: 'row',
        alignItems: 'center',
        borderWidth: 1,
        borderRadius: 999,
        paddingVertical: 6,
        paddingHorizontal: 12,
    },
    exitText: { fontSize: 9, letterSpacing: 1 },
    more: { flex: 1, paddingHorizontal: 18, gap: 12 },
});
