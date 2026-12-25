import { createContext, useContext } from 'react';
import type { EditorApi } from './api';

export type EditorContextValue = {
    api: EditorApi;
    media: string[];
    onMediaAdded: (src: string) => void;
};

export const EditorContext = createContext<EditorContextValue | null>(null);

export function useEditorContext(): EditorContextValue {
    const context = useContext(EditorContext);
    if (!context) {
        throw new Error('EditorContext is missing');
    }
    return context;
}
