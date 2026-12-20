import React from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { Icon, IconName } from '../components/Icon';
import { TabKey } from '../state/store';

// Pill dock — плавающая нижняя панель навигации:
// position: in-flow, margin: 16px, border-radius: 999.
// Вкладки: Session · Character · Journal · Party. Home-indicator остаётся снизу свободным.

type Item = { key: TabKey; label: string; icon: IconName };

const ITEMS: Item[] = [
    { key: 'session', label: 'Session', icon: 'magnifier' },
    { key: 'character', label: 'Character', icon: 'user' },
    { key: 'journal', label: 'Journal', icon: 'book' },
    { key: 'party', label: 'Party', icon: 'users' },
];

export const FloatingDock: React.FC<{
    active: TabKey;
    onSelect: (t: TabKey) => void;
    inFlow?: boolean;
}> = ({ active, onSelect, inFlow = true }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();

    return (
        <View
            pointerEvents="box-none"
            style={[
                inFlow ? styles.inFlowWrap : styles.overlayWrap,
                { paddingBottom: Math.max(insets.bottom, 8) },
            ]}
        >
            <View
                style={[
                    styles.dock,
                    {
                        backgroundColor: c.bg2 ?? c.surfaceAlt,
                        borderColor: c.stroke ?? c.border,
                    },
                    theme.effects?.dockShadow,
                ]}
            >
                {ITEMS.map((it) => {
                    const isActive = active === it.key;
                    const fg = isActive ? c.accent : c.inkMuted ?? c.textSecondary;
                    return (
                        <Pressable
                            key={it.key}
                            onPress={() => onSelect(it.key)}
                            hitSlop={6}
                            accessibilityRole="tab"
                            accessibilityState={{ selected: isActive }}
                            style={[
                                styles.tab,
                                isActive
                                    ? { backgroundColor: c.accentSoft ?? c.amberFill ?? c.surfaceHighlight }
                                    : null,
                            ]}
                        >
                            <Icon name={it.icon} size={18} color={fg} />
                            <Text
                                theme={theme}
                                variant="mono"
                                style={[styles.label, { color: fg }]}
                            >
                                {it.label}
                            </Text>
                        </Pressable>
                    );
                })}
            </View>
        </View>
    );
};

const styles = StyleSheet.create({
    inFlowWrap: {
        paddingHorizontal: 16,
        paddingTop: 6,
    },
    overlayWrap: {
        position: 'absolute',
        left: 0,
        right: 0,
        bottom: 0,
        paddingHorizontal: 16,
    },
    dock: {
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'space-between',
        borderWidth: 1,
        borderRadius: 999,
        padding: 5,
        gap: 4,
        shadowColor: '#000',
        shadowOffset: { width: 0, height: 6 },
        shadowOpacity: 0.35,
        shadowRadius: 20,
        elevation: 10,
    },
    tab: {
        flex: 1,
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'center',
        gap: 5,
        borderRadius: 999,
        paddingVertical: 9,
        paddingHorizontal: 8,
    },
    label: {
        fontSize: 10.5,
        letterSpacing: 0.3,
    },
});
