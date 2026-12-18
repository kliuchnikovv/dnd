import React, { useMemo, useRef } from 'react';
import { KeyboardAvoidingView, Platform, ScrollView, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { useTheme } from '../theme/ThemeContext';
import { OptionsRail, Composer } from '../components/turnview';
import { Feed, turnViewToFeedItems } from '../components/feed';
import { TurnView } from '../turnview/types';
import { Intent } from '../turnview/intents';

// CaseChatScreen — всё взаимодействие с кейсом как чат: мастер пишет, игрок пишет.
// Лента — набор элементов {side, kind}, каждый рисуется своим рендерером (components/feed).
// Варианты-чипы над полем ввода. Без хедера сцены: описание места приходит прозой Мастера.
export const CaseChatScreen: React.FC<{
    view: TurnView;
    onIntent: (i: Intent) => void;
    /** Тап по мини-карте в ленте — открыть экран карты. */
    onOpenMap?: () => void;
}> = ({ view, onIntent, onOpenMap }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const scrollRef = useRef<ScrollView>(null);

    // Вид хода → элементы ленты. Протокол не меняется: адаптер раскладывает блоки прозы.
    const items = useMemo(() => turnViewToFeedItems(view), [view]);

    // В виджете отладки не автоскроллим к низу — так видна вся лента сверху.
    const autoScroll = process.env.EXPO_PUBLIC_DEV_LOGIN !== '1';

    return (
        <KeyboardAvoidingView
            style={[styles.root, { backgroundColor: c.background }]}
            behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        >
            <ScrollView
                ref={scrollRef}
                style={styles.feed}
                contentContainerStyle={[styles.thread, { paddingTop: insets.top + 56 }]}
                showsVerticalScrollIndicator={false}
                onContentSizeChange={() => {
                    if (autoScroll) scrollRef.current?.scrollToEnd({ animated: true });
                }}
            >
                <Feed items={items} onOpenMap={onOpenMap} />
            </ScrollView>

            <View
                style={[
                    styles.dock,
                    {
                        backgroundColor: c.background,
                        borderTopColor: c.hairline,
                        paddingBottom: insets.bottom + 8,
                    },
                ]}
            >
                <OptionsRail options={view.options} onIntent={onIntent} layout="rail" />
                <Composer onIntent={onIntent} />
            </View>
        </KeyboardAvoidingView>
    );
};

const styles = StyleSheet.create({
    root: { flex: 1 },
    feed: { flex: 1 },
    thread: { paddingHorizontal: 18, paddingBottom: 20, gap: 12 },
    dock: { paddingHorizontal: 18, paddingTop: 10, borderTopWidth: 1, gap: 10 },
});
