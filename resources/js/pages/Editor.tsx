import EditorApp from '../editor/EditorApp';
import type { EditorState } from '../editor/types';

export default function Editor({ state }: { state: EditorState }) {
    return <EditorApp initialState={state} />;
}
