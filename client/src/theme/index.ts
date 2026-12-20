import { oneDarkTheme } from './oneDark';
import { retroSunsetTheme } from './retroSunset';
import { serikaDarkTheme } from './serikaDark';
import { tokyoNightTheme } from './tokyoNight';
import { visualStudioLightTheme } from './visualStudioLight';
import { retroPastelTheme } from './retroPastel';
import { deepOceanTheme } from './deepOcean';
import { darkMinimalTheme } from './darkMinimal';
import { nightDetectiveTheme } from './nightDetective';
import { coralEmberDarkTheme, coralEmberLightTheme } from './coralEmber';
import { ThemeDescriptor, ThemeName } from './types';

export const themes: Record<ThemeName, ThemeDescriptor> = {
    coralEmberDark: coralEmberDarkTheme,
    coralEmberLight: coralEmberLightTheme,
    nightDetective: nightDetectiveTheme,
    tokyoNight: tokyoNightTheme,
    oneDark: oneDarkTheme,
    visualStudioLight: visualStudioLightTheme,
    serikaDark: serikaDarkTheme,
    retroSunset: retroSunsetTheme,
    retroPastel: retroPastelTheme,
    deepOcean: deepOceanTheme,
    darkMinimal: darkMinimalTheme,
};

export const defaultThemeName: ThemeName = 'coralEmberDark';

export const activeTheme = themes[defaultThemeName];
export const theme = activeTheme.colors;
export const palette = activeTheme.palette;

export {
    coralEmberDark,
    coralEmberDarkPalette,
    coralEmberDarkTheme,
    coralEmberFonts,
    coralEmberLight,
    coralEmberLightPalette,
    coralEmberLightTheme,
    coralEmberRadius,
    coralEmberScales,
    coralEmberShapes,
    coralEmberThemes,
    coralEmberTypography,
    interFamilyForWeight,
    mixHex,
    withAlpha,
} from './coralEmber';
export { defaultShapes } from './tokens';
export type {
    BubbleTailRadii,
    ThemeColors,
    ThemeDescriptor,
    ThemeEffects,
    ThemeFonts,
    ThemeName,
    ThemePalette,
    ThemeShapes,
} from './types';
