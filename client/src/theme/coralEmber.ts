import { defaultMotion, defaultShapes, defaultSpacing } from './tokens';
import type {
    ThemeColors,
    ThemeDescriptor,
    ThemeEffects,
    ThemeFonts,
    ThemePalette,
    ThemeRadius,
    ThemeTypography,
} from './types';

// Coral Ember design system (dark + light parity), pulled from Keystone and
// specified in docs/design/2026-12-18-chat-like-ui-redesign.md §Design system.

/** Linear RGB mix of two 6-digit hex colors: `weight` of `fgHex` over `1 - weight` of `bgHex`. */
export function mixHex(fgHex: string, bgHex: string, fgWeight: number): string {
    const parse = (hex: string): [number, number, number] => {
        const clean = hex.replace('#', '');
        return [
            parseInt(clean.slice(0, 2), 16),
            parseInt(clean.slice(2, 4), 16),
            parseInt(clean.slice(4, 6), 16),
        ];
    };
    const [r1, g1, b1] = parse(fgHex);
    const [r2, g2, b2] = parse(bgHex);
    const w = Math.max(0, Math.min(1, fgWeight));
    const mix = (a: number, b: number) => Math.round(a * w + b * (1 - w));
    const toHex = (n: number) => n.toString(16).padStart(2, '0');
    return `#${toHex(mix(r1, r2))}${toHex(mix(g1, g2))}${toHex(mix(b1, b2))}`;
}

/** Convert a 6-digit hex color to `rgba(r, g, b, alpha)`. */
export function withAlpha(hex: string, alpha: number): string {
    const clean = hex.replace('#', '');
    const r = parseInt(clean.slice(0, 2), 16);
    const g = parseInt(clean.slice(2, 4), 16);
    const b = parseInt(clean.slice(4, 6), 16);
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

/**
 * Font-family identifiers loaded via @expo-google-fonts/inter and
 * @expo-google-fonts/jetbrains-mono (see theme/fonts.ts).
 *
 * Italic is intentionally excluded from default typography variants and
 * reserved for emphasizing a single important word.
 */
export const coralEmberFonts: ThemeFonts = {
    regular: 'Inter_400Regular',
    medium: 'Inter_500Medium',
    semibold: 'Inter_600SemiBold',
    bold: 'Inter_700Bold',
    italic: 'Inter_400Regular_Italic',
    mono: 'JetBrainsMono_400Regular',
    monoMedium: 'JetBrainsMono_500Medium',
    monoBold: 'JetBrainsMono_700Bold',
};

/** Resolve an Inter font family from a React Native numeric fontWeight. */
export function interFamilyForWeight(weight?: string): string {
    switch (weight) {
        case '700':
        case '800':
        case '900':
        case 'bold':
            return coralEmberFonts.bold;
        case '600':
            return coralEmberFonts.semibold;
        case '500':
            return coralEmberFonts.medium;
        default:
            return coralEmberFonts.regular;
    }
}

export const coralEmberTypography: ThemeTypography = {
    display: { fontFamily: coralEmberFonts.bold, fontSize: 24, lineHeight: 30, fontWeight: '700' },
    title: { fontFamily: coralEmberFonts.semibold, fontSize: 18, lineHeight: 24, fontWeight: '600' },
    body: { fontFamily: coralEmberFonts.regular, fontSize: 15, lineHeight: 22, fontWeight: '400' },
    caption: { fontFamily: coralEmberFonts.medium, fontSize: 12, lineHeight: 16, fontWeight: '500' },
    mono: { fontFamily: coralEmberFonts.monoMedium, fontSize: 12, lineHeight: 16, fontWeight: '500' },
};

export const coralEmberRadius: ThemeRadius = {
    sm: 6,
    md: 12,
    lg: 18, // multi-row cards (action panels, compact cards)
    xl: 20, // larger multi-row cards (breakdown sheets)
    pill: 999, // controls, chips, dock buttons, avatars
};

export const coralEmberShapes = defaultShapes;

// Raw scale definitions (dark + light parity)
export const coralEmberScales = {
    dark: {
        bg: ['#13100f', '#1f1917', '#2b2320'] as const,
        border: '#40332e',
        borderStrong: '#56453e',
        fg: ['#f0e4e0', '#a08f88', '#70605a'] as const,
        accent: '#f87171',
        accentAlt: '#fca5a5',
        ok: '#4ade80',
        warn: '#fbbf24',
        ally: '#60a5fa',
        blood: '#991b1b',
    },
    light: {
        bg: ['#f5f0ec', '#ebe4dd', '#ddd3c8'] as const,
        border: '#c7b9ad',
        borderStrong: '#b0a092',
        fg: ['#1f1917', '#6b5f57', '#9a8c82'] as const,
        accent: '#c23838',
        accentAlt: '#9e2a2a',
        ok: '#2e7d4a',
        warn: '#a67208',
        ally: '#2d5f9e',
        blood: '#8f1d1d',
    },
} as const;

type ScaleVariant = keyof typeof coralEmberScales;

function buildPalette(variant: ScaleVariant): ThemePalette {
    const s = coralEmberScales[variant];
    return {
        red: s.accent,
        orange: s.warn,
        yellow: s.warn,
        green: s.ok,
        cyan: s.ally,
        blue: s.ally,
        magenta: s.accent,
        purple: s.ally,
        white: variant === 'dark' ? s.fg[0] : '#ffffff',
        fg: s.fg[0],
        black: variant === 'dark' ? s.bg[0] : s.fg[0],
        bg: s.bg[0],
        gutterGrey: s.bg[2],
        commentGrey: s.fg[2],
        selection: s.bg[2],
        background: s.bg[0],
        foreground: s.fg[0],
        currentLine: s.bg[1],
        comment: s.fg[2],
    };
}

function buildColors(variant: ScaleVariant): ThemeColors {
    const s = coralEmberScales[variant];
    const [bg0, bg1, bg2] = s.bg;
    const [fg0, fg1, fg2] = s.fg;
    const isDark = variant === 'dark';

    const accentSoft = withAlpha(s.accent, isDark ? 0.14 : 0.12);
    const npcBubbleBg = mixHex(s.accent, bg2, 0.12);
    const npcBubbleBorder = withAlpha(s.accent, 0.35);

    return {
        // Base ThemeColors contract
        attention: s.accent,
        background: bg0,
        icon: fg1,
        text: fg0,
        fadedText: fg2,
        accent: s.accent,
        accentAlt: s.accentAlt,
        border: s.border,
        textSecondary: fg1,
        textPrimary: fg0,
        surface: bg1,
        surfaceAlt: bg2,
        surfaceHighlight: bg2,
        primary: s.accent,
        error: s.accent,
        card: bg1,
        warning: s.warn,
        success: s.ok,
        info: s.ally,
        codeBg: bg1,
        codeInlineBg: bg2,
        codeText: fg0,
        blockquoteBg: bg1,
        blockquoteBorder: s.accent,
        // Existing semantic extension slots (keeps legacy screens harmonious)
        bgDeep: bg0,
        hairline: s.border,
        stroke: s.border,
        strokeStrong: s.borderStrong,
        inkSecondary: fg1,
        inkMuted: fg2,
        inkFaint: fg2,
        amberText: s.accent,
        amberFill: accentSoft,
        amberHi: s.accentAlt,
        moss: s.ok,
        blood: s.blood,
        bloodAccent: s.accent,
        slate: s.ally,
        wound: s.blood,
        // Coral Ember canonical scale
        bg0,
        bg1,
        bg2,
        fg0,
        fg1,
        fg2,
        accentSoft,
        ok: s.ok,
        warn: s.warn,
        ally: s.ally,
        npcBubbleBg,
        npcBubbleBorder,
    };
}

function buildEffects(variant: ScaleVariant): ThemeEffects {
    const s = coralEmberScales[variant];
    const isDark = variant === 'dark';

    return {
        cardShadowRaised: isDark
            ? {
                  shadowColor: '#000000',
                  shadowOffset: { width: 0, height: 8 },
                  shadowOpacity: 0.45,
                  shadowRadius: 16,
                  elevation: 8,
              }
            : {
                  shadowColor: '#1f1917',
                  shadowOffset: { width: 0, height: 4 },
                  shadowOpacity: 0.1,
                  shadowRadius: 12,
                  elevation: 4,
              },
        cardShadowInset: isDark
            ? {
                  shadowColor: '#000000',
                  shadowOffset: { width: 0, height: 2 },
                  shadowOpacity: 0.35,
                  shadowRadius: 6,
              }
            : {
                  shadowColor: '#1f1917',
                  shadowOffset: { width: 0, height: 1 },
                  shadowOpacity: 0.08,
                  shadowRadius: 4,
              },
        cardBorderRadius: coralEmberShapes.card,
        cardPadding: 14,
        glassBackground: isDark ? 'rgba(31, 25, 23, 0.78)' : 'rgba(235, 228, 221, 0.82)',
        glassBorderColor: withAlpha(s.border, isDark ? 0.85 : 0.9),
        glassBorderWidth: 1,
        blurIntensity: 24,
        blurTint: isDark ? 'dark' : 'light',
        buttonShadowRaised: isDark
            ? {
                  shadowColor: '#000000',
                  shadowOffset: { width: 0, height: 4 },
                  shadowOpacity: 0.35,
                  shadowRadius: 10,
                  elevation: 5,
              }
            : {
                  shadowColor: '#1f1917',
                  shadowOffset: { width: 0, height: 2 },
                  shadowOpacity: 0.12,
                  shadowRadius: 8,
                  elevation: 3,
              },
        buttonShadowPressed: {
            shadowColor: isDark ? '#000000' : '#1f1917',
            shadowOffset: { width: 0, height: 1 },
            shadowOpacity: isDark ? 0.25 : 0.08,
            shadowRadius: 4,
        },
        iconBgBackground: withAlpha(s.accent, isDark ? 0.14 : 0.12),
        iconBgBorderColor: withAlpha(s.accent, 0.3),
        // Pill dock shadow per §Pill dock:
        // 6/20 rgba(0,0,0,.35) dark · 4/16 rgba(31,25,23,.12) light
        dockShadow: isDark
            ? {
                  shadowColor: '#000000',
                  shadowOffset: { width: 0, height: 6 },
                  shadowOpacity: 0.35,
                  shadowRadius: 20,
                  elevation: 10,
              }
            : {
                  shadowColor: '#1f1917',
                  shadowOffset: { width: 0, height: 4 },
                  shadowOpacity: 0.12,
                  shadowRadius: 16,
                  elevation: 6,
              },
    };
}

export const coralEmberDarkTheme: ThemeDescriptor = {
    id: 'coralEmberDark',
    name: 'Coral Ember Dark',
    variant: 'dark',
    palette: buildPalette('dark'),
    colors: buildColors('dark'),
    effects: buildEffects('dark'),
    spacing: defaultSpacing,
    radius: coralEmberRadius,
    shapes: coralEmberShapes,
    typography: coralEmberTypography,
    fonts: coralEmberFonts,
    motion: defaultMotion,
};

export const coralEmberLightTheme: ThemeDescriptor = {
    id: 'coralEmberLight',
    name: 'Coral Ember Light',
    variant: 'light',
    palette: buildPalette('light'),
    colors: buildColors('light'),
    effects: buildEffects('light'),
    spacing: defaultSpacing,
    radius: coralEmberRadius,
    shapes: coralEmberShapes,
    typography: coralEmberTypography,
    fonts: coralEmberFonts,
    motion: defaultMotion,
};

export const coralEmberThemes = {
    dark: coralEmberDarkTheme,
    light: coralEmberLightTheme,
} as const;

export const coralEmberDark = coralEmberDarkTheme.colors;
export const coralEmberLight = coralEmberLightTheme.colors;
export const coralEmberDarkPalette = coralEmberDarkTheme.palette;
export const coralEmberLightPalette = coralEmberLightTheme.palette;
