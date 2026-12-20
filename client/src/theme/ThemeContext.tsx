import React, { createContext, useContext, useEffect, useState } from 'react';
import AsyncStorage from '@react-native-async-storage/async-storage';
import {
    defaultShapes,
    defaultThemeName,
    themes,
    ThemeName,
    ThemeColors,
    ThemeEffects,
    ThemePalette,
    ThemeShapes,
} from './index';
import type { ThemeDescriptor } from './types';

interface ThemeContextType {
    theme: ThemeColors;
    palette: ThemePalette;
    effects: ThemeEffects | undefined;
    shapes: ThemeShapes;
    variant: 'light' | 'dark';
    themeName: ThemeName;
    setTheme: (name: ThemeName) => void;
    descriptor: ThemeDescriptor;
}

const ThemeContext = createContext<ThemeContextType | undefined>(undefined);

export const ThemeProvider: React.FC<{
    children: React.ReactNode;
    initialTheme?: ThemeName;
}> = ({ children, initialTheme = defaultThemeName }) => {
    const [themeName, setThemeName] = useState<ThemeName>(initialTheme);

    useEffect(() => {
        const loadTheme = async () => {
            try {
                const storedTheme = await AsyncStorage.getItem('app_theme');
                if (storedTheme && themes[storedTheme as ThemeName]) {
                    setThemeName(storedTheme as ThemeName);
                }
            } catch (error) {
                console.error('Failed to load theme', error);
            }
        };
        loadTheme();
    }, []);

    const setTheme = async (name: ThemeName) => {
        try {
            setThemeName(name);
            await AsyncStorage.setItem('app_theme', name);
        } catch (error) {
            console.error('Failed to save theme', error);
        }
    };

    const active = themes[themeName];
    const value: ThemeContextType = {
        theme: active.colors,
        palette: active.palette,
        effects: active.effects,
        shapes: active.shapes ?? defaultShapes,
        variant: active.variant,
        themeName,
        setTheme,
        descriptor: active,
    };

    return (
        <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
    );
};

export const useTheme = () => {
    const context = useContext(ThemeContext);
    if (context === undefined) {
        throw new Error('useTheme must be used within a ThemeProvider');
    }
    return context;
};
