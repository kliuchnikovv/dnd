import React, { useEffect, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, TextInput, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { Button, Card, Text } from '@genie/ds';
import { useTheme } from '../theme/ThemeContext';
import { Archetype, ArchetypeCatalogue, createCharacter, listArchetypes } from '../net/charactersClient';
import { Ruleset, useCharacters } from '../state/characters';
import { secureTokenStore } from '../auth/tokenStore';

// Character creation (14a, wizard) — a warm onboarding, not a "D&D sheet".
// Three steps: first the ruleset, then an archetype from that rule's
// catalogue, then the name.
//
// The catalogue comes from the SERVER, not from a fixture here: the list of
// archetypes and the sheet that comes out of them are one and the same
// knowledge, and the two must not drift apart. The character is made on the
// server too — the sheet is the rule's own language, and the client does not
// speak it.
//
// Without a server the screen cannot offer a character: there is no
// catalogue to read and no id the server would accept. That is honest —
// the offline path is the mock fixtures, which play a finished game, not one
// being created.

const RULESETS: { code: Ruleset; label: string }[] = [
    { code: 'threshold', label: 'Threshold' },
    { code: 'dnd5e', label: 'D&D 5e' },
];

export const CharacterCreateScreen: React.FC<{
    onDone?: (createdCharacterId?: string) => void;
    onCancel?: () => void;
}> = ({ onDone, onCancel }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    const insets = useSafeAreaInsets();
    const add = useCharacters((s) => s.add);

    const [pickedRuleset, setPickedRuleset] = useState<Ruleset | null>(null);
    const [catalogue, setCatalogue] = useState<ArchetypeCatalogue | null>(null);
    const [catalogueError, setCatalogueError] = useState<string | null>(null);
    const [loadingCatalogue, setLoadingCatalogue] = useState(false);
    const [pickedArchetype, setPickedArchetype] = useState<string | null>(null);
    const [name, setName] = useState('');
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);

    // The step is derived from the selection, not stored on its own — the map cannot
    // fall out of sync with a "step on its own, choice on its own" split.
    const step = pickedRuleset === null ? 0 : pickedArchetype === null ? 1 : 2;

    const back = () => {
        if (step === 2) setPickedArchetype(null);
        else if (step === 1) {
            setPickedRuleset(null);
            setCatalogue(null);
            setCatalogueError(null);
        }
    };

    // The catalogue of the chosen rule. Read from the server, because the
    // archetype is an id the server resolves against its own catalogue.
    useEffect(() => {
        if (!pickedRuleset) return;
        let alive = true;
        setLoadingCatalogue(true);
        setCatalogueError(null);
        setCatalogue(null);
        listArchetypes(pickedRuleset)
            .then((cat) => {
                if (alive) setCatalogue(cat);
            })
            .catch((e) => {
                if (alive) setCatalogueError((e as Error).message);
            })
            .finally(() => {
                if (alive) setLoadingCatalogue(false);
            });
        return () => { alive = false; };
    }, [pickedRuleset]);

    const onSave = async () => {
        if (!pickedRuleset || !pickedArchetype) return;
        setSaving(true);
        setError(null);
        try {
            const token = await secureTokenStore.load();
            if (!token) throw new Error('no token — sign in again');
            // The character is made on the server: the sheet is the rule's own
            // language, and the id it returns is the one POST /sessions takes.
            const created = await createCharacter(token.accessToken, name.trim(), pickedRuleset, pickedArchetype);
            await add(created);
            onDone?.(created.id);
        } catch (e) {
            setError((e as Error).message);
        } finally {
            setSaving(false);
        }
    };

    const archetypes: Archetype[] = catalogue?.archetypes ?? [];

    return (
        <View style={[styles.root, { backgroundColor: c.background }]}>
            <ScrollView
                contentContainerStyle={[styles.content, { paddingTop: insets.top + 16, paddingBottom: insets.bottom + 120 }]}
                showsVerticalScrollIndicator={false}
            >
                <View style={styles.topBar}>
                    <Text theme={theme} variant="mono" style={[styles.stepLabel, { color: c.inkMuted }]}>
                        NEW CHARACTER · STEP {step + 1} OF 3
                    </Text>
                    {(onCancel || onDone) ? (
                        <Pressable
                            onPress={() => (onCancel ? onCancel() : onDone?.())}
                            hitSlop={8}
                            accessibilityLabel="Cancel character creation"
                            style={[styles.cancelPill, { backgroundColor: c.surface, borderColor: c.stroke ?? c.border }]}
                        >
                            <Text theme={theme} variant="mono" style={[styles.cancelText, { color: c.inkMuted }]}>
                                Cancel
                            </Text>
                        </Pressable>
                    ) : null}
                </View>
                <View style={styles.progress}>
                    {[0, 1, 2].map((i) => (
                        <View
                            key={i}
                            style={[styles.segment, { backgroundColor: i <= step ? c.accent : c.stroke ?? c.border }]}
                        />
                    ))}
                </View>

                {step === 0 ? (
                    <>
                        <Text theme={theme} variant="title" style={{ color: c.text }}>
                            Which rules do we play?
                        </Text>
                        {RULESETS.map((r) => (
                            <RulesetCard key={r.code} label={r.label} onPick={() => setPickedRuleset(r.code)} />
                        ))}
                    </>
                ) : null}

                {step === 1 && pickedRuleset ? (
                    <>
                        <Text theme={theme} variant="title" style={{ color: c.text }}>
                            Who are you in this port?
                        </Text>
                        {loadingCatalogue ? (
                            <Text theme={theme} variant="body" style={{ color: c.inkSecondary }}>
                                loading the archetypes…
                            </Text>
                        ) : null}
                        {catalogueError ? (
                            <Text theme={theme} variant="body" tone="error" style={{ color: c.inkSecondary }}>
                                {catalogueError}
                            </Text>
                        ) : null}
                        {archetypes.map((a) => (
                            <ArchetypeCard
                                key={a.id}
                                archetype={a}
                                selected={pickedArchetype === a.id}
                                onPick={() => setPickedArchetype(a.id)}
                            />
                        ))}
                        {catalogue && !loadingCatalogue ? (
                            <Text theme={theme} variant="mono" style={{ color: c.inkFaint }}>
                                {catalogue.archetypes.length} archetypes · stat budget {catalogue.stat_budget}, max {catalogue.stat_max}
                            </Text>
                        ) : null}
                    </>
                ) : null}

                {step === 2 ? (
                    <>
                        <Text theme={theme} variant="title" style={{ color: c.text }}>
                            What is your name?
                        </Text>
                        <TextInput
                            value={name}
                            onChangeText={setName}
                            placeholder="the detective's name"
                            placeholderTextColor={c.inkFaint}
                            style={[styles.nameInput, { borderColor: c.stroke ?? c.border, color: c.text, backgroundColor: c.surface, fontFamily: 'PTSerif_400Regular' }]}
                        />
                    </>
                ) : null}
            </ScrollView>

            {step > 0 ? (
                <View style={[styles.footer, { backgroundColor: c.background, borderTopColor: c.hairline, paddingBottom: insets.bottom + 8 }]}>
                    <Button theme={theme} label="back" variant="secondary" style={styles.backBtn} onPress={back} />
                    {step === 2 ? (
                        <Button
                            theme={theme}
                            label="create"
                            variant="primary"
                            style={styles.saveBtn}
                            loading={saving}
                            disabled={name.trim().length === 0}
                            onPress={onSave}
                        />
                    ) : null}
                </View>
            ) : null}

            {error ? (
                <View style={[styles.errorBar, { backgroundColor: c.background, borderTopColor: c.hairline }]}>
                    <Text theme={theme} variant="caption" tone="error" style={{ color: c.inkSecondary }}>
                        {error}
                    </Text>
                </View>
            ) : null}
        </View>
    );
};

const RulesetCard: React.FC<{ label: string; onPick: () => void }> = ({ label, onPick }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    return (
        <Pressable onPress={onPick}>
            <Card theme={theme} surface="surface" radius="lg" bordered style={[styles.arch, { borderColor: c.hairline }]}>
                <Text theme={theme} variant="title" style={{ color: c.text }}>
                    {label}
                </Text>
            </Card>
        </Pressable>
    );
};

const ArchetypeCard: React.FC<{ archetype: Archetype; selected: boolean; onPick: () => void }> = ({ archetype, selected, onPick }) => {
    const { descriptor: theme } = useTheme();
    const c = theme.colors;
    return (
        <Pressable onPress={onPick}>
            <Card
                theme={theme}
                surface={selected ? 'surfaceHighlight' : 'surface'}
                radius="lg"
                bordered
                style={[styles.arch, { borderColor: selected ? c.accent : c.hairline }]}
            >
                <View style={styles.archHead}>
                    <Text theme={theme} variant="title" style={{ color: c.text }}>
                        {archetype.name}
                    </Text>
                    {selected ? (
                        <Text theme={theme} variant="mono" style={{ color: c.amberText }}>
                            ✓
                        </Text>
                    ) : null}
                </View>
                <Text theme={theme} variant="body" style={[styles.archBlurb, { color: c.inkSecondary }]}>
                    {archetype.blurb}
                </Text>
                <Text theme={theme} variant="mono" style={{ color: c.inkFaint }}>
                    {archetype.stats.map((s) => `${s.label} ${s.value}`).join(' · ')}
                </Text>
            </Card>
        </Pressable>
    );
};

const styles = StyleSheet.create({
    root: { flex: 1 },
    content: { paddingHorizontal: 20, gap: 14 },
    topBar: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 10 },
    cancelPill: { borderWidth: 1, borderRadius: 999, paddingVertical: 6, paddingHorizontal: 12 },
    cancelText: { fontSize: 11 },
    progress: { flexDirection: 'row', gap: 6, marginBottom: 4 },
    segment: { flex: 1, height: 3, borderRadius: 2 },
    stepLabel: { letterSpacing: 1.2, fontSize: 11 },
    nameInput: { borderWidth: 1, borderRadius: 10, paddingHorizontal: 14, paddingVertical: 12, fontSize: 16 },
    arch: { padding: 14, gap: 6 },
    archHead: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' },
    archBlurb: { fontSize: 13, lineHeight: 18 },
    footer: { flexDirection: 'row', gap: 10, paddingHorizontal: 20, paddingTop: 12, borderTopWidth: StyleSheet.hairlineWidth },
    backBtn: { flex: 1 },
    saveBtn: { flex: 2 },
    errorBar: { paddingHorizontal: 20, paddingTop: 8, borderTopWidth: StyleSheet.hairlineWidth },
});
