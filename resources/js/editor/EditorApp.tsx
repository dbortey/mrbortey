import { useMemo, useState } from 'react';
import { api } from './api';
import { EditorContext } from './context';
import DesignPanel from './panels/DesignPanel';
import GlobalPanel from './panels/GlobalPanel';
import HistoryDialog from './panels/HistoryDialog';
import PagesPanel from './panels/PagesPanel';
import WorksPanel from './panels/WorksPanel';
import PreviewPane from './preview/PreviewPane';
import type { EditorState, PageDoc, ProjectDoc, SiteDoc } from './types';

type Tab = 'pages' | 'works' | 'design' | 'global';

const TABS: { key: Tab; label: string }[] = [
    { key: 'pages', label: 'Pages' },
    { key: 'works', label: 'Works' },
    { key: 'design', label: 'Design' },
    { key: 'global', label: 'Global' },
];

export default function EditorApp({ initialState }: { initialState: EditorState }) {
    const [baseline, setBaseline] = useState(initialState);
    const [site, setSite] = useState<SiteDoc>(initialState.site);
    const [pages, setPages] = useState<Record<string, PageDoc>>(initialState.pages);
    const [works, setWorks] = useState<ProjectDoc[]>(initialState.works);
    const [tokens, setTokens] = useState<Record<string, string>>(initialState.tokens);
    const [media, setMedia] = useState<string[]>(initialState.media);
    const [tab, setTab] = useState<Tab>('pages');
    const [pageName, setPageName] = useState(() => {
        const names = Object.keys(initialState.schema.pages);
        return names.includes('home') ? 'home' : (names[0] ?? '');
    });
    const [selectedSlug, setSelectedSlug] = useState<string | null>(null);
    const [reloadKey, setReloadKey] = useState(0);
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [historyTarget, setHistoryTarget] = useState<string | null>(null);

    const dirtyTargets = useMemo(() => {
        const targets: string[] = [];
        if (JSON.stringify(site) !== JSON.stringify(baseline.site)) {
            targets.push('site');
        }
        if (JSON.stringify(works) !== JSON.stringify(baseline.works)) {
            targets.push('works');
        }
        if (JSON.stringify(tokens) !== JSON.stringify(baseline.tokens)) {
            targets.push('tokens');
        }
        for (const name of Object.keys(pages)) {
            if (JSON.stringify(pages[name]) !== JSON.stringify(baseline.pages[name])) {
                targets.push(`page-${name}`);
            }
        }
        return targets;
    }, [baseline, pages, site, tokens, works]);

    const currentTarget =
        tab === 'pages' ? `page-${pageName}` : tab === 'works' ? 'works' : tab === 'design' ? 'tokens' : 'site';
    const dirty = dirtyTargets.includes(currentTarget);

    const previewUrl = useMemo(() => {
        if (tab === 'works') {
            const slug =
                selectedSlug && works.some((project) => project.slug === selectedSlug) ? selectedSlug : works[0]?.slug;
            return slug ? `/works/${slug}` : '/works';
        }
        if (tab === 'pages') {
            if (pageName === 'work') {
                const slug = works[0]?.slug;
                return slug ? `/works/${slug}` : '/works';
            }
            return baseline.schema.pages[pageName]?.path ?? '/';
        }
        return '/';
    }, [baseline.schema.pages, pageName, selectedSlug, tab, works]);

    const contextValue = useMemo(
        () => ({
            api,
            media,
            onMediaAdded: (src: string) => setMedia((current) => (current.includes(src) ? current : [src, ...current])),
        }),
        [media],
    );

    async function save() {
        if (saving || !dirty) {
            return;
        }
        setSaving(true);
        setError(null);
        try {
            if (tab === 'pages') {
                await api.savePage(pageName, pages[pageName]);
                setBaseline((current) => ({
                    ...current,
                    pages: { ...current.pages, [pageName]: pages[pageName] },
                }));
            } else if (tab === 'works') {
                await api.saveWorks(works);
                setBaseline((current) => ({ ...current, works }));
            } else if (tab === 'design') {
                const changed: Record<string, string> = {};
                for (const [name, value] of Object.entries(tokens)) {
                    if (baseline.tokens[name] !== value) {
                        changed[name] = value;
                    }
                }
                await api.saveTokens(changed);
                setBaseline((current) => ({ ...current, tokens: { ...current.tokens, ...changed } }));
            } else {
                await api.saveSite(site);
                setBaseline((current) => ({ ...current, site }));
            }
            setReloadKey((key) => key + 1);
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Save failed');
        } finally {
            setSaving(false);
        }
    }

    async function reloadFromServer() {
        const fresh = await api.state();
        setBaseline(fresh);
        setSite(fresh.site);
        setPages(fresh.pages);
        setWorks(fresh.works);
        setTokens(fresh.tokens);
        setMedia(fresh.media);
        setReloadKey((key) => key + 1);
    }

    return (
        <EditorContext.Provider value={contextValue}>
            <div
                className="fixed inset-0 z-50 flex flex-col bg-slate-950 text-slate-100"
                style={{ fontFamily: 'Inter, system-ui, sans-serif' }}
            >
                <header className="flex items-center gap-4 border-b border-slate-700 bg-slate-900 px-4 py-2">
                    <h1 className="text-sm font-semibold">Visual Editor</h1>
                    <nav className="flex items-center gap-1">
                        {TABS.map((entry) => (
                            <button
                                key={entry.key}
                                type="button"
                                className={`rounded px-3 py-1 text-sm ${
                                    tab === entry.key ? 'bg-violet-600 text-white' : 'text-slate-300 hover:bg-slate-800'
                                }`}
                                onClick={() => setTab(entry.key)}
                            >
                                {entry.label}
                            </button>
                        ))}
                    </nav>
                    <div className="ml-auto flex items-center gap-3">
                        {dirty && <span className="text-xs text-amber-400">Unsaved changes</span>}
                        {error && (
                            <span className="max-w-[420px] truncate text-xs text-rose-400" title={error}>
                                {error}
                            </span>
                        )}
                        <button
                            type="button"
                            className="rounded border border-slate-600 px-2 py-1 text-xs hover:bg-slate-800"
                            onClick={() => setHistoryTarget(currentTarget)}
                        >
                            History
                        </button>
                        <button
                            type="button"
                            disabled={!dirty || saving}
                            className="rounded bg-violet-600 px-3 py-1 text-sm font-medium text-white disabled:opacity-40"
                            onClick={() => void save()}
                        >
                            {saving ? 'Saving…' : 'Save'}
                        </button>
                    </div>
                </header>
                <div className="flex min-h-0 flex-1">
                    <aside className="w-[460px] shrink-0 overflow-y-auto border-r border-slate-700 bg-slate-900 p-4">
                        {tab === 'pages' && (
                            <PagesPanel
                                schema={baseline.schema}
                                pages={pages}
                                pageName={pageName}
                                onPageChange={setPageName}
                                onChange={(name, doc) => setPages((current) => ({ ...current, [name]: doc }))}
                            />
                        )}
                        {tab === 'works' && (
                            <WorksPanel
                                schema={baseline.schema}
                                works={works}
                                onChange={setWorks}
                                selectedSlug={selectedSlug}
                                onSelect={setSelectedSlug}
                            />
                        )}
                        {tab === 'design' && (
                            <DesignPanel schema={baseline.schema} tokens={tokens} onChange={setTokens} />
                        )}
                        {tab === 'global' && <GlobalPanel site={site} onChange={setSite} />}
                    </aside>
                    <main className="min-w-0 flex-1">
                        <PreviewPane url={previewUrl} reloadKey={reloadKey} tokens={baseline.tokens} />
                    </main>
                </div>
                {historyTarget && (
                    <HistoryDialog
                        target={historyTarget}
                        onClose={() => setHistoryTarget(null)}
                        onRestored={() => void reloadFromServer()}
                    />
                )}
            </div>
        </EditorContext.Provider>
    );
}
