export type ThemeName =
    | 'coralEmberDark'
    | 'coralEmberLight'
    | 'nightDetective'
    | 'tokyoNight'
    | 'oneDark'
    | 'visualStudioLight'
    | 'serikaDark'
    | 'retroSunset'
    | 'retroPastel'
    | 'deepOcean'
    | 'darkMinimal';

export type ThemePalette = {
    red: string;
    orange: string;
    yellow: string;
    green: string;
    cyan: string;
    blue: string;
    magenta: string;
    purple: string; // Added for ActiveTaskCard component
    white: string;
    fg: string;
    black: string;
    bg: string;
    gutterGrey: string;
    commentGrey: string;
    selection?: string;
    background: string;
    foreground: string;
    currentLine?: string;
    comment?: string;
};

export type ThemeColors = {
    attention: string;
    background: string;
    icon: string;
    text: string;
    fadedText: string;
    accent: string;
    accentAlt: string;
    border: string;
    textSecondary: string;
    textPrimary: string;
    surface: string;
    surfaceAlt: string;
    surfaceHighlight: string;
    primary?: string;
    error?: string;
    card?: string;
    // Extended semantic colors
    warning?: string;
    success?: string;
    info?: string;
    // Source-specific colors for visual diversity
    calendar?: string;
    email?: string;
    task?: string;
    // Code colors
    codeBg?: string;
    codeInlineBg?: string;
    codeText?: string;
    // Blockquote colors
    blockquoteBg?: string;
    blockquoteBorder?: string;
    // --- Дознание («Ночной детектив») semantic extensions ---
    // Depth / surfaces beyond the base contract.
    bgDeep?: string;
    hairline?: string;
    stroke?: string;
    strokeStrong?: string;
    // Ink hierarchy (warm paper text).
    inkSecondary?: string;
    inkMuted?: string;
    inkFaint?: string;
    // Amber accent family ("one lantern").
    amberText?: string;
    amberFill?: string;
    amberHi?: string;
    // Role colors keyed to turn-view descriptors:
    //   moss  → confirmed fact (corroboration ✓)
    //   blood → refusal / accusation (Outcome.Tier "fail", counters)
    //   slate → Master voice (Block.Kind "gm")
    //   wound → harm pip / negative world event
    moss?: string;
    blood?: string;
    bloodAccent?: string;
    slate?: string;
    wound?: string;
    // --- Coral Ember semantic scale (dark + light parity) ---
    /** Page / canvas ground (dark #13100f · light #f5f0ec). */
    bg0?: string;
    /** Primary elevated surface / card (dark #1f1917 · light #ebe4dd). */
    bg1?: string;
    /** Secondary elevated surface / bubble / dock (dark #2b2320 · light #ddd3c8). */
    bg2?: string;
    /** Primary foreground text (dark #f0e4e0 · light #1f1917). */
    fg0?: string;
    /** Secondary foreground text (dark #a08f88 · light #6b5f57). */
    fg1?: string;
    /** Muted / tertiary foreground text (dark #70605a · light #9a8c82). */
    fg2?: string;
    /** Soft wash of the coral accent for selected tabs/chips. */
    accentSoft?: string;
    /** Semantic ok / success (dark #4ade80 · light #2e7d4a). */
    ok?: string;
    /** Semantic warn / caution (dark #fbbf24 · light #a67208). */
    warn?: string;
    /** Semantic ally / party side-chat (dark #60a5fa · light #2d5f9e). */
    ally?: string;
    /** Tinted NPC bubble fill: mix(accent 12%, bg2). */
    npcBubbleBg?: string;
    /** Tinted NPC bubble border: 1px solid mix(accent 35%). */
    npcBubbleBorder?: string;
};

export type ShadowStyle = {
    shadowColor: string;
    shadowOffset: { width: number; height: number };
    shadowOpacity: number;
    shadowRadius: number;
    elevation?: number;
};

export type ThemeEffects = {
    cardShadowRaised: ShadowStyle;
    cardShadowInset: ShadowStyle;
    cardBorderRadius: number;
    cardPadding: number;
    glassBackground: string;
    glassBorderColor: string;
    glassBorderWidth: number;
    blurIntensity: number;
    blurTint: string;
    buttonShadowRaised: ShadowStyle;
    buttonShadowPressed: ShadowStyle;
    iconBgBackground: string;
    iconBgBorderColor: string;
    dockShadow?: ShadowStyle;
};

export type ThemeSpacing = {
    xs: number;
    sm: number;
    md: number;
    lg: number;
    xl: number;
    xxl: number;
};

export type ThemeRadius = {
    sm: number;
    md: number;
    lg: number;
    xl: number;
    pill: number;
};

export type BubbleTailRadii = {
    borderTopLeftRadius: number;
    borderTopRightRadius: number;
    borderBottomRightRadius: number;
    borderBottomLeftRadius: number;
};

export type ThemeShapes = {
    /** Interactive controls, chips, dock buttons, avatars — fully round (999). */
    pill: number;
    /** Multi-row cards & action panels (18) — never pill so end-caps don't clip text. */
    card: number;
    /** Larger multi-row cards & breakdown sheets (20). */
    cardLg: number;
    /** Chat bubble asymmetric corner radii (CSS order: TL TR BR BL). */
    bubble: {
        /** GM narration & inline-map bubbles: 4 / 22 / 22 / 22. */
        gm: BubbleTailRadii;
        /** NPC dialogue bubbles: 4 / 22 / 22 / 22. */
        npc: BubbleTailRadii;
        /** Player message & roll bubbles: 22 / 22 / 4 / 22. */
        player: BubbleTailRadii;
    };
};

export type ThemeFonts = {
    regular: string;
    medium: string;
    semibold: string;
    bold: string;
    /** Reserved for emphasizing a single important word — never a default style. */
    italic: string;
    mono: string;
    monoMedium: string;
    monoBold: string;
};

export type TypographyVariant = {
    fontFamily: string;
    fontSize: number;
    lineHeight: number;
    fontWeight:
        | 'normal'
        | 'bold'
        | '100'
        | '200'
        | '300'
        | '400'
        | '500'
        | '600'
        | '700'
        | '800'
        | '900';
    letterSpacing?: number;
};

export type ThemeTypography = {
    display: TypographyVariant;
    title: TypographyVariant;
    body: TypographyVariant;
    caption: TypographyVariant;
    mono: TypographyVariant;
};

export type ThemeMotion = {
    fast: number;
    base: number;
    slow: number;
};

export type ThemeDescriptor = {
    id: ThemeName;
    name: string;
    variant: 'light' | 'dark';
    palette: ThemePalette;
    colors: ThemeColors;
    effects?: ThemeEffects;
    spacing: ThemeSpacing;
    radius: ThemeRadius;
    shapes?: ThemeShapes;
    typography: ThemeTypography;
    fonts?: ThemeFonts;
    motion: ThemeMotion;
};
