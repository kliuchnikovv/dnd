import { useEffect, useState } from 'react';
import { StatusBar } from 'expo-status-bar';
import { ActivityIndicator, StyleSheet, View } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { useStore } from 'zustand';

import { ThemeProvider } from './src/theme/ThemeContext';
import { useAppFonts } from './src/theme/fonts';
import { nightDetectiveTheme } from './src/theme/nightDetective';
import { authStore } from './src/state/useAuth';
import { useCharacters } from './src/state/characters';
import { screenFor } from './src/state/gate';
import { useAppStore } from './src/state/store';
import { SignInScreen } from './src/screens/auth/SignInScreen';
import { SessionSelectScreen, SessionPick } from './src/screens/session/SessionSelectScreen';
import { SessionScreen } from './src/screens/session/SessionScreen';
import { VignetteScreen } from './src/components/vignette/VignetteScreen';
import { CharacterCreateScreen } from './src/screens/CharacterCreateScreen';

export default function App() {
    const fontsLoaded = useAppFonts();
    const status = useStore(authStore, (s) => s.status);
    const [pick, setPick] = useState<SessionPick | null>(null);
    const [creatingCharacter, setCreatingCharacter] = useState(false);

    useEffect(() => {
        authStore.getState().restore();
        void useCharacters.getState().hydrate();
    }, []);

    // Локальный авто-вход для отладки на симуляторе: сервер с DEV_AUTH=1 отдаёт
    // сессию по POST /auth/dev. Флаг окружения — в прод-сборке его нет.
    useEffect(() => {
        if (process.env.EXPO_PUBLIC_DEV_LOGIN !== '1') return;
        if (authStore.getState().status !== 'signedOut') return;
        void authStore.getState().devLogin('dev@example.com');
    }, [status]);

    // Отладка: открываем сразу вкладку сессии (тап по табу в headless-симуляторе
    // недоступен). Флаг окружения — в прод-сборке его нет.
    useEffect(() => {
        if (process.env.EXPO_PUBLIC_DEV_LOGIN !== '1') return;
        if (status !== 'signedIn') return;
        useAppStore.getState().setTab('case');
    }, [status]);

    useEffect(() => {
        if (status !== 'signedIn') {
            setPick(null);
            setCreatingCharacter(false);
        }
    }, [status]);

    useEffect(() => {
        console.log('[App] fontsLoaded:', fontsLoaded, 'status:', status, 'screen:', screenFor(status));
    }, [fontsLoaded, status]);

    const screen = screenFor(status);

    return (
        <GestureHandlerRootView style={{ flex: 1 }}>
            <SafeAreaProvider>
                <ThemeProvider>
                    <View style={[styles.root, { backgroundColor: nightDetectiveTheme.colors.background }]}>
                        {!fontsLoaded ? (
                            <View style={styles.center}>
                                <ActivityIndicator color="#ffffff" size="large" />
                            </View>
                        ) : screen === 'app' ? (
                            pick ? (
                                pick.kind === 'vignette' ? (
                                    <VignetteScreen chatId={pick.chatId} />
                                ) : (
                                    <SessionScreen chatId={pick.chatId} />
                                )
                            ) : creatingCharacter ? (
                                <CharacterCreateScreen onDone={() => setCreatingCharacter(false)} />
                            ) : (
                                <SessionSelectScreen onPick={setPick} onCreateCharacter={() => setCreatingCharacter(true)} />
                            )
                        ) : screen === 'signin' ? (
                            <SignInScreen />
                        ) : (
                            <View style={styles.center}>
                                <ActivityIndicator color="#ffffff" size="large" />
                            </View>
                        )}
                        <StatusBar style="light" />
                    </View>
                </ThemeProvider>
            </SafeAreaProvider>
        </GestureHandlerRootView>
    );
}

const styles = StyleSheet.create({
    root: {
        flex: 1,
    },
    center: {
        flex: 1,
        alignItems: 'center',
        justifyContent: 'center',
    },
});
