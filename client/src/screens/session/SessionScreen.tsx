import React, { useEffect, useMemo, useState } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Spinner, Text } from '@genie/ds';
import { useTheme } from '../../theme/ThemeContext';
import { useAppStore } from '../../state/store';
import { useTurnView } from '../../state/useTurnView';
import { AppShell } from '../../navigation/AppShell';
import { NetSource, wsUrlFrom } from '../../net/netSource';
import { apiBaseUrl } from '../../net/config';
import { secureTokenStore } from '../../auth/tokenStore';
import { authStore } from '../../state/useAuth';

const REFRESH_MARGIN_MS = 60_000;

async function getToken(): Promise<string> {
    const t = await secureTokenStore.load();
    if (!t) throw new Error('No token');
    if (t.expiresAt * 1000 - Date.now() < REFRESH_MARGIN_MS) {
        await authStore.getState().refresh();
        const nt = await secureTokenStore.load();
        if (!nt) throw new Error('Token refresh failed');
        return nt.accessToken;
    }
    return t.accessToken;
}

function onAuthLost(): void {
    void authStore.getState().logout();
}

export const SessionScreen: React.FC<{
    chatId: string;
    onExitSession?: () => void;
    onCreateCharacter?: () => void;
}> = ({ chatId, onExitSession, onCreateCharacter }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const setSource = useAppStore((s) => s.setSource);
    const setChatId = useAppStore((s) => s.setChatId);
    const [connectError, setConnectError] = useState<string | null>(null);

    const net = useMemo(
        () => new NetSource({ chatId, wsUrl: wsUrlFrom(apiBaseUrl()), getToken, onAuthLost }),
        [chatId],
    );

    useEffect(() => {
        setSource(net);
        setChatId(chatId);
        setConnectError(null);
        net.connect().catch((e) => setConnectError((e as Error).message));
        return () => { net.close(); setChatId(null); };
    }, [net, setSource, setChatId, chatId]);

    const { view } = useTurnView(net);

    if (view.version === 0) {
        return (
            <View style={[styles.center, { backgroundColor: c.background, paddingTop: insets.top }]}>
                <Spinner theme={theme} size="lg" />
                <Text theme={theme} variant="caption" style={{ color: c.inkMuted, marginTop: 12 }}>
                    Connecting…
                </Text>
                {connectError ? (
                    <Text theme={theme} variant="caption" tone="error" style={styles.error}>
                        {connectError}
                    </Text>
                ) : null}
                {connectError && onExitSession ? (
                    <Pressable
                        onPress={onExitSession}
                        style={[styles.backBtn, { backgroundColor: c.surface, borderColor: c.stroke ?? c.border }]}
                    >
                        <Text theme={theme} variant="mono" style={[styles.backText, { color: c.text }]}>
                            Back to Sessions
                        </Text>
                    </Pressable>
                ) : null}
            </View>
        );
    }

    return <AppShell onExitSession={onExitSession} onCreateCharacter={onCreateCharacter} />;
};

const styles = StyleSheet.create({
    center: {
        flex: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
    error: {
        textAlign: 'center',
        marginTop: 8,
        paddingHorizontal: 24,
    },
    backBtn: {
        marginTop: 16,
        borderWidth: 1,
        borderRadius: 999,
        paddingVertical: 9,
        paddingHorizontal: 16,
    },
    backText: {
        fontSize: 12,
    },
});
