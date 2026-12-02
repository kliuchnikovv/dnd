import React from 'react';

import { useTurnView } from '../state/useTurnView';
import { useAppStore } from '../state/store';
import { CaseChatScreen } from './CaseChatScreen';

// Сессия (таб «Дело») — чат с Мастером. Вся механика (сцена, диалог, варианты)
// течёт единым потоком — как в консольном прототипе tui.
export const SessionScreen: React.FC = () => {
    const source = useAppStore((s) => s.source);
    const { view, send } = useTurnView(source);

    return <CaseChatScreen view={view} onIntent={send} />;
};
