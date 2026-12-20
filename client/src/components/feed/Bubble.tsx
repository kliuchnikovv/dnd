import React from 'react';
import { StyleSheet, View } from 'react-native';
import type { StyleProp, ViewStyle } from 'react-native';

import { useTheme } from '../../theme/ThemeContext';
import { FeedSide } from './types';

// Bubble — единственное место, где живёт правило асимметричного хвоста.
// Мастер/NPC: 4/22/22/22 (хвост сверху слева). Игрок: 22/22/4/22 (хвост снизу справа).
// Ни один элемент ленты не рисуется ВНЕ пузыря — этот примитив держит инвариант.
//
// Радиус 999 (pill) НЕ используется: у полностью круглого пузыря «съедаются» углы текста,
// поэтому хвост — это отдельный радиус в 4 px, а остальные углы скруглены на 22.

/** Радиус хвоста: угол, у которого пузырь «выступает» к собеседнику. */
export const TAIL_RADIUS = 4;
/** Радиус остальных углов пузыря. */
export const BODY_RADIUS = 22;

export interface BubbleProps {
    side: FeedSide;
    /** Поверхность пузыря. */
    background?: string;
    /** Цвет рамки (1px solid). */
    borderColor?: string;
    /** Доступное имя пузыря (например, «Сводчатый зал» для карты). */
    accessibilityLabel?: string;
    /** Дополнительные стили поверх вычисленных. */
    style?: StyleProp<ViewStyle>;
    children?: React.ReactNode;
}

/** Асимметричные радиусы для стороны разговора. */
export const bubbleRadii = (side: FeedSide) =>
    side === 'player'
        ? {
              borderTopLeftRadius: BODY_RADIUS,
              borderTopRightRadius: BODY_RADIUS,
              borderBottomRightRadius: TAIL_RADIUS,
              borderBottomLeftRadius: BODY_RADIUS,
          }
        : {
              borderTopLeftRadius: TAIL_RADIUS,
              borderTopRightRadius: BODY_RADIUS,
              borderBottomRightRadius: BODY_RADIUS,
              borderBottomLeftRadius: BODY_RADIUS,
          };

/** Выравнивание по горизонтали: игрок справа, остальные слева, система по центру. */
export const bubbleAlign = (side: FeedSide): ViewStyle =>
    side === 'player'
        ? { alignSelf: 'flex-end' }
        : side === 'system'
          ? { alignSelf: 'center' }
          : { alignSelf: 'flex-start' };

export const Bubble: React.FC<BubbleProps> = ({
    side,
    background,
    borderColor,
    accessibilityLabel,
    style,
    children,
}) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;

    return (
        <View
            testID="feed-bubble"
            accessibilityLabel={accessibilityLabel}
            style={[
                styles.bubble,
                bubbleRadii(side),
                bubbleAlign(side),
                {
                    backgroundColor: background ?? c.surface,
                    borderColor: borderColor ?? c.stroke ?? c.border,
                },
                style,
            ]}
        >
            {children}
        </View>
    );
};

const styles = StyleSheet.create({
    bubble: {
        maxWidth: '86%',
        borderWidth: 1,
        paddingHorizontal: 14,
        paddingVertical: 10,
        gap: 4,
    },
});
