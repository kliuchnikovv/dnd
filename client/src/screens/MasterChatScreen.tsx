import React, { useEffect, useMemo, useRef, useState } from 'react';
import {
    KeyboardAvoidingView,
    Platform,
    Pressable,
    ScrollView,
    StyleSheet,
    View,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Card, Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { Icon } from '../components/Icon';
import { StreamingCursor } from '../components/turnview/StreamingCursor';
import { TypingIndicator } from '../components/turnview/TypingIndicator';
import { Composer } from '../components/turnview';
import { MasterChatSource, MasterMessage } from '../net/masterChatSource';
import { wsUrlFrom } from '../net/netSource';
import { apiBaseUrl } from '../net/config';
import { Intent } from '../turnview/intents';

interface Props {
    chatId: string;
    getToken: () => Promise<string>;
    onAuthLost: () => void;
    onClose: () => void;
}

function useMasterChat(chatId: string, getToken: () => Promise<string>, onAuthLost: () => void) {
    const src = useMemo(
        () => new MasterChatSource({ chatId, wsUrl: wsUrlFrom(apiBaseUrl()), getToken, onAuthLost }),
        // eslint-disable-next-line react-hooks/exhaustive-deps
        [chatId],
    );
    const [messages, setMessages] = useState<MasterMessage[]>(() => src.current());

    useEffect(() => {
        src.connect().catch(() => {});
        const unsub = src.subscribe(setMessages);
        return () => { unsub(); src.close(); };
    }, [src]);

    return { messages, send: (text: string) => src.send(text) };
}

// MasterChatScreen — прямая беседа с Мастером вне хода, как чат в Nomi.
// Пользователь слева (или верх), Мастер с меткой GM справа... нет — по
// соглашению DnD-приложения: Мастер слева (как NPC), игрок справа.
export const MasterChatScreen: React.FC<Props> = ({ chatId, getToken, onAuthLost, onClose }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const scrollRef = useRef<ScrollView>(null);

    const { messages, send } = useMasterChat(chatId, getToken, onAuthLost);

    const handleIntent = (intent: Intent) => {
        if (intent.kind === 'free') {
            send(intent.text);
        }
    };

    return (
        <KeyboardAvoidingView
            style={[styles.root, { backgroundColor: c.background }]}
            behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        >
            <View
                style={[
                    styles.header,
                    { paddingTop: insets.top + 48, borderBottomColor: c.hairline, backgroundColor: c.background },
                ]}
            >
                <Pressable onPress={onClose} hitSlop={10} style={styles.back} accessibilityLabel="Закрыть чат с Мастером">
                    <Icon name="back" size={22} color={c.inkMuted ?? c.textSecondary} />
                </Pressable>
                <View style={styles.headTitles}>
                    <Text theme={theme} variant="title" style={{ color: c.text }}>
                        Мастер
                    </Text>
                    <Text theme={theme} variant="mono" style={[styles.sub, { color: c.slate }]}>
                        ПРЯМАЯ БЕСЕДА
                    </Text>
                </View>
            </View>

            <ScrollView
                ref={scrollRef}
                style={styles.feed}
                contentContainerStyle={styles.thread}
                showsVerticalScrollIndicator={false}
                onContentSizeChange={() => scrollRef.current?.scrollToEnd({ animated: true })}
            >
                {messages.length === 0 ? (
                    <Text theme={theme} variant="body" style={[styles.empty, { color: c.inkFaint }]}>
                        Задайте Мастеру любой вопрос о мире…
                    </Text>
                ) : null}
                {messages.map((msg, i) => {
                    if (msg.role === 'user') {
                        return (
                            <Card
                                key={i}
                                theme={theme}
                                surface="surfaceHighlight"
                                radius="lg"
                                style={styles.playerBubble}
                            >
                                <Text theme={theme} variant="body" style={{ color: c.text }}>
                                    {msg.text}
                                </Text>
                            </Card>
                        );
                    }
                    const isPending = !!msg.streaming && msg.text.trim() === '';
                    return (
                        <View key={i} style={styles.masterBlock}>
                            <Text theme={theme} variant="mono" style={[styles.speaker, { color: c.slate }]}>
                                МАСТЕР
                            </Text>
                            {isPending ? (
                                <TypingIndicator color={c.accent} />
                            ) : (
                                <Text theme={theme} variant="body" style={{ color: c.inkSecondary }}>
                                    {msg.text}
                                    {msg.streaming ? <StreamingCursor color={c.accent} /> : null}
                                </Text>
                            )}
                        </View>
                    );
                })}
            </ScrollView>

            <View
                style={[
                    styles.dock,
                    { backgroundColor: c.background, borderTopColor: c.hairline, paddingBottom: insets.bottom + 8 },
                ]}
            >
                <Composer onIntent={handleIntent} placeholder="спросить Мастера…" />
            </View>
        </KeyboardAvoidingView>
    );
};

const styles = StyleSheet.create({
    root: { flex: 1 },
    header: {
        flexDirection: 'row',
        alignItems: 'center',
        gap: 10,
        paddingHorizontal: 16,
        paddingBottom: 10,
        borderBottomWidth: 1,
    },
    back: { padding: 2 },
    headTitles: { gap: 2 },
    sub: { fontSize: 9.5, letterSpacing: 1.2 },
    feed: { flex: 1 },
    thread: { paddingHorizontal: 18, paddingVertical: 14, gap: 12 },
    empty: { textAlign: 'center', marginTop: 32, fontStyle: 'italic' },
    masterBlock: { gap: 4 },
    speaker: { fontSize: 9.5, letterSpacing: 1.4 },
    playerBubble: { alignSelf: 'flex-end', maxWidth: '82%' },
    dock: { paddingHorizontal: 18, paddingTop: 10, borderTopWidth: 1 },
});
