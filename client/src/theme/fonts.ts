import { useFonts } from 'expo-font';
import { Inter_400Regular } from '@expo-google-fonts/inter/400Regular';
import { Inter_400Regular_Italic } from '@expo-google-fonts/inter/400Regular_Italic';
import { Inter_500Medium } from '@expo-google-fonts/inter/500Medium';
import { Inter_600SemiBold } from '@expo-google-fonts/inter/600SemiBold';
import { Inter_700Bold } from '@expo-google-fonts/inter/700Bold';
import { JetBrainsMono_400Regular } from '@expo-google-fonts/jetbrains-mono/400Regular';
import { JetBrainsMono_500Medium } from '@expo-google-fonts/jetbrains-mono/500Medium';
import { JetBrainsMono_700Bold } from '@expo-google-fonts/jetbrains-mono/700Bold';
import {
    PTSerif_400Regular,
    PTSerif_400Regular_Italic,
    PTSerif_700Bold,
    PTSerif_700Bold_Italic,
} from '@expo-google-fonts/pt-serif';
import {
    IBMPlexMono_400Regular,
    IBMPlexMono_500Medium,
    IBMPlexMono_700Bold,
} from '@expo-google-fonts/ibm-plex-mono';
import {
    PTSans_400Regular,
    PTSans_700Bold,
} from '@expo-google-fonts/pt-sans';

// Family keys here must equal the fontFamily strings used in theme/coralEmber.ts
// (Inter + JetBrains Mono) and theme/nightDetective.ts (PT Serif / IBM Plex Mono / PT Sans).
export const APP_FONTS = {
    Inter_400Regular,
    Inter_400Regular_Italic,
    Inter_500Medium,
    Inter_600SemiBold,
    Inter_700Bold,
    JetBrainsMono_400Regular,
    JetBrainsMono_500Medium,
    JetBrainsMono_700Bold,
    PTSerif_400Regular,
    PTSerif_400Regular_Italic,
    PTSerif_700Bold,
    PTSerif_700Bold_Italic,
    IBMPlexMono_400Regular,
    IBMPlexMono_500Medium,
    IBMPlexMono_700Bold,
    PTSans_400Regular,
    PTSans_700Bold,
};

export function useAppFonts(): boolean {
    const [loaded, error] = useFonts(APP_FONTS);
    if (error) console.error('[fonts] load error:', error);
    return loaded;
}
