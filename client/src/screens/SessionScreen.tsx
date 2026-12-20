import React from 'react';

import { useTurnView } from '../state/useTurnView';
import { useAppStore } from '../state/store';
import { CaseChatScreen } from './CaseChatScreen';

export const SessionScreen: React.FC<{
    onExitSession?: () => void;
    onCreateCharacter?: () => void;
}> = ({ onExitSession, onCreateCharacter }) => {
    const source = useAppStore((s) => s.source);
    const { view, send } = useTurnView(source);

    return (
        <CaseChatScreen
            view={view}
            onIntent={send}
            onExitSession={onExitSession}
            onCreateCharacter={onCreateCharacter}
        />
    );
};
