import React from 'react';
import { StyleSheet, View } from 'react-native';

import { FeedItemView } from './registry';
import { FeedItem } from './types';

// Feed — список элементов ленты. Каждый элемент уходит в реестр по ключу {side, kind};
// лента ничего не знает про то, как именно рисуется конкретный вид.
//
// Лента — единственная точка расширения для Мастера: сервер кладёт сюда дескрипторы,
// клиент подбирает рендерер.

export interface FeedProps {
    items: FeedItem[];
    /** Тап по мини-карте — открыть экран карты. */
    onOpenMap?: () => void;
    /** Подпись голоса по умолчанию (например, «МАСТЕР»). */
    label?: string;
}

export const Feed: React.FC<FeedProps> = ({ items, onOpenMap, label }) => {
    if (!items || items.length === 0) return null;

    return (
        <View style={styles.feed}>
            {items.map((item, i) => (
                <FeedItemView key={item.id ?? `${item.side}:${item.kind}:${i}`} item={item} onOpenMap={onOpenMap} label={label} />
            ))}
        </View>
    );
};

const styles = StyleSheet.create({
    feed: { gap: 10 },
});
