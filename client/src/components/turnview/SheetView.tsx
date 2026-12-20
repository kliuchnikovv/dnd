import React from 'react';
import { StyleSheet, View } from 'react-native';

import { Text } from '@genie/ds';
import { useTheme } from '../../theme/ThemeContext';

// SheetView — лист персонажа целиком.
//
// Лист — это словарь ПРАВИЛА: у пятерки это str/dex/…/ac/weapons, у порога —
// attrs{body,edge,mind,will} с тегами и умениями. Клиент не знает имён этих
// полей (и не должен: словарь правила — его дело), поэтому лист рисуется
// СТРУКТУРНО: всё, что пришло, — либо число, либо список, либо объект.
//
// Числа, чьи имена похожи на характеристики, идут плиткой (их читают взглядом);
// всё остальное — строками «подпись: значение». Ничего не отбрасывается и
// ничего не додумывается.

// Слова, которыми правило называет характеристики. Клиент не знает, какие
// характеристики у правила, — он узнаёт их по имени: правило назвало их
// «Str», значит это характеристика, и её хочется видеть крупно.
//
// Список намеренно короткий и общий: «str» — пятерка, «внимание» — порог.
// Всё остальное (prof, ac, max_hp) — числа, но не характеристики, и плиткой
// им место не нужно.
const ABILITY_HINTS = [
    'str', 'dex', 'con', 'int', 'wis', 'cha',
    'body', 'edge', 'mind', 'will',
    'внимание', 'убеждение', 'напор', 'выносливость',
];

/** One line of the sheet: a label and a value, already rendered. */
export type SheetRow = {
    key: string;
    value: string;
    /** Ability tiles are drawn big; everything else is a plain row. */
    ability?: boolean;
    /** Short label for the tile: the leaf name, without the path to it. */
    abilityLabel?: string;
};

export function sheetRows(sheet: unknown): SheetRow[] {
    const out: SheetRow[] = [];

    const visit = (obj: unknown, prefix: string) => {
        if (!obj || typeof obj !== 'object' || Array.isArray(obj)) return;
        for (const [k, v] of Object.entries(obj as Record<string, unknown>)) {
            if (v === null || v === undefined) continue;
            const label = prefix ? `${prefix} ${k}` : k;

            if (Array.isArray(v)) {
                const rendered = v
                    .map((item) => renderArrayItem(item))
                    .filter((s): s is string => !!s);
                if (rendered.length > 0) {
                    out.push({ key: label, value: rendered.join(' · ') });
                }
                continue;
            }
            if (typeof v === 'object') {
                // A nested object: keep walking. Its scalars become rows of their
                // own, so a sheet of nested groups still reads as a list.
                visit(v, label);
                continue;
            }
            const ability = isAbility(k, prefix);
            out.push({
                key: label,
                value: String(v),
                ability,
                // Плитка подписана листом: «BODY», а не «ATTRS BODY».
                abilityLabel: ability ? k : undefined,
            });
        }
    };

    visit(sheet, '');
    return out;
}

// isAbility — характеристика ли это.
//
// По имени: правило само назвало свои характеристики. «prof» и «ac» —
// характеристиками не являются, хотя тоже числа.
//
// Имя ищется и с путём, и без: у порога характеристики лежат во вложенном
// объекте («attrs.body»), и они всё равно характеристики — путь только
// показывается подписью.
function isAbility(key: string, prefix: string): boolean {
    const k = key.toLowerCase();
    if (ABILITY_HINTS.includes(k)) return true;
    // Вложенный путь: «attrs body» — характеристика, если «body» ею является.
    if (!prefix) return false;
    const leaf = prefix.split(' ').pop()?.toLowerCase() ?? '';
    return ABILITY_HINTS.includes(leaf);
}

// renderArrayItem — одна запись массива.
//
// Массив в листе — это список: навыки, спасброски, оружие, теги. Запись
// может быть строкой («stealth») или объектом (оружие: name/reach/attack/
// damage). Объект показываем его полями через «:», иначе он превратился бы в
// «[object Object]».
function renderArrayItem(item: unknown): string {
    if (item === null || item === undefined) return '';
    if (typeof item !== 'object') return String(item);
    const parts: string[] = [];
    for (const [k, v] of Object.entries(item as Record<string, unknown>)) {
        if (v === null || v === undefined) continue;
        if (typeof v === 'object') continue;
        parts.push(`${k} ${String(v)}`);
    }
    return parts.join(' ');
}

/** SheetView — лист, разложенный по пунктам. */
export const SheetView: React.FC<{ sheet?: unknown }> = ({ sheet }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const rows = sheetRows(sheet);
    if (rows.length === 0) return null;

    const abilities = rows.filter((r) => r.ability);
    const rest = rows.filter((r) => !r.ability);

    return (
        <View style={styles.wrap}>
            {abilities.length > 0 ? (
                <View style={styles.abilityGrid}>
                    {abilities.map((r, i) => (
                        <View key={`${r.key}-${i}`} style={[styles.ability, { borderColor: c.stroke ?? c.border }]}>
                            <Text theme={theme} variant="mono" style={[styles.abilityLabel, { color: c.inkMuted }]}>
                                {(r.abilityLabel ?? r.key).toUpperCase()}
                            </Text>
                            <Text theme={theme} variant="title" style={{ color: c.text }}>
                                {r.value}
                            </Text>
                        </View>
                    ))}
                </View>
            ) : null}

            {rest.length > 0 ? (
                <View style={[styles.card, { backgroundColor: c.surface, borderColor: c.hairline ?? c.border }]}>
                    <Text theme={theme} variant="mono" style={[styles.cardLabel, { color: c.inkMuted }]}>
                        SHEET
                    </Text>
                    {rest.map((r, i) => (
                        <View key={`${r.key}-${i}`} style={styles.row}>
                            <Text theme={theme} variant="body" style={[styles.rowKey, { color: c.inkMuted ?? c.textSecondary }]}>
                                {r.key}
                            </Text>
                            <Text theme={theme} variant="body" style={[styles.rowValue, { color: c.text }]}>
                                {r.value}
                            </Text>
                        </View>
                    ))}
                </View>
            ) : null}
        </View>
    );
};

const styles = StyleSheet.create({
    wrap: { gap: 12 },
    card: { borderWidth: 1, borderRadius: 18, padding: 14, gap: 8 },
    cardLabel: { fontSize: 9.5, letterSpacing: 1.4 },
    abilityGrid: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
    ability: {
        minWidth: 72,
        flexGrow: 1,
        borderWidth: 1,
        borderRadius: 14,
        paddingVertical: 10,
        paddingHorizontal: 12,
        alignItems: 'center',
        gap: 2,
    },
    abilityLabel: { fontSize: 9, letterSpacing: 0.8 },
    row: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-start', gap: 12 },
    rowKey: { flexShrink: 1 },
    rowValue: { flexShrink: 1, textAlign: 'right' },
});
