import { useEffect, useState } from 'react';
import { api } from '../api';
import type { Snapshot } from '../types';

type Props = {
    target: string;
    onClose: () => void;
    onRestored: () => void;
};

export default function HistoryDialog({ target, onClose, onRestored }: Props) {
    const [snapshots, setSnapshots] = useState<Snapshot[] | null>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        let active = true;
        api.history(target)
            .then((list) => {
                if (active) {
                    setSnapshots(list);
                }
            })
            .catch((err: unknown) => {
                if (active) {
                    setError(err instanceof Error ? err.message : 'Could not load history');
                }
            });
        return () => {
            active = false;
        };
    }, [target]);

    async function restore(id: string) {
        if (!window.confirm('Restore this version? The current content is saved as a snapshot first.')) {
            return;
        }
        setBusy(true);
        setError(null);
        try {
            await api.restore(target, id);
            onRestored();
            onClose();
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Restore failed');
        } finally {
            setBusy(false);
        }
    }

    return (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60" onClick={onClose}>
            <div
                className="max-h-[70vh] w-[440px] overflow-y-auto rounded-lg border border-slate-700 bg-slate-900 p-4"
                onClick={(event) => event.stopPropagation()}
            >
                <div className="mb-3 flex items-center justify-between">
                    <h2 className="text-sm font-semibold">History — {target}</h2>
                    <button type="button" className="text-xs text-slate-400 hover:text-white" onClick={onClose}>
                        Close
                    </button>
                </div>
                {error && <p className="mb-2 text-xs text-rose-400">{error}</p>}
                {snapshots === null && !error && <p className="text-xs text-slate-400">Loading…</p>}
                {snapshots && snapshots.length === 0 && (
                    <p className="text-xs text-slate-400">
                        No snapshots yet — every save keeps the previous version here.
                    </p>
                )}
                <ul className="space-y-1">
                    {snapshots?.map((snapshot) => (
                        <li
                            key={snapshot.id}
                            className="flex items-center justify-between rounded border border-slate-700 px-2 py-1 text-xs"
                        >
                            <span>{new Date(snapshot.modifiedAt).toLocaleString()}</span>
                            <button
                                type="button"
                                disabled={busy}
                                className="rounded bg-violet-600 px-2 py-0.5 text-white disabled:opacity-50"
                                onClick={() => void restore(snapshot.id)}
                            >
                                Restore
                            </button>
                        </li>
                    ))}
                </ul>
            </div>
        </div>
    );
}
