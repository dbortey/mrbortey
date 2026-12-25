import { useEffect, useRef, useState } from 'react';

const PRESETS = [
    { label: 'Mobile', width: 390 },
    { label: 'Tablet', width: 820 },
    { label: 'Desktop', width: 1440 },
];

const PREVIEW_HEIGHT = 900;

type Props = {
    url: string;
    reloadKey: number;
    tokens: Record<string, string>;
};

export default function PreviewPane({ url, reloadKey, tokens }: Props) {
    const [viewport, setViewport] = useState(1440);
    const [paneWidth, setPaneWidth] = useState(0);
    const paneRef = useRef<HTMLDivElement>(null);
    const iframeRef = useRef<HTMLIFrameElement>(null);

    function applyTokens() {
        const document = iframeRef.current?.contentDocument;
        if (!document) {
            return;
        }
        const root = document.documentElement;
        for (const [name, value] of Object.entries(tokens)) {
            root.style.setProperty(name, value);
        }
    }

    useEffect(() => {
        const element = paneRef.current;
        if (!element) {
            return;
        }
        const observer = new ResizeObserver((entries) => {
            setPaneWidth(entries[0]?.contentRect.width ?? 0);
        });
        observer.observe(element);
        return () => observer.disconnect();
    }, []);

    useEffect(() => {
        applyTokens();
    });

    const scale = paneWidth > 0 ? Math.min(1, paneWidth / viewport) : 1;

    return (
        <div className="flex h-full min-h-0 flex-col">
            <div className="flex items-center gap-2 border-b border-slate-700 bg-slate-900 px-3 py-2">
                {PRESETS.map((preset) => (
                    <button
                        key={preset.width}
                        type="button"
                        className={`rounded px-2 py-1 text-xs ${
                            viewport === preset.width
                                ? 'bg-violet-600 text-white'
                                : 'bg-slate-800 text-slate-300 hover:bg-slate-700'
                        }`}
                        onClick={() => setViewport(preset.width)}
                    >
                        {preset.label} {preset.width}
                    </button>
                ))}
                <input
                    type="range"
                    min={320}
                    max={1600}
                    step={10}
                    value={viewport}
                    onChange={(event) => setViewport(Number(event.target.value))}
                    className="ml-2 w-40"
                    aria-label="Preview width"
                />
                <span className="text-xs text-slate-500">
                    {viewport}px{scale < 1 ? ` (${Math.round(scale * 100)}%)` : ''}
                </span>
            </div>
            <div ref={paneRef} className="min-h-0 flex-1 overflow-auto bg-slate-950 p-3">
                <div
                    className="mx-auto overflow-hidden rounded border border-slate-700 bg-white shadow-lg"
                    style={{ width: viewport * scale, height: PREVIEW_HEIGHT * scale }}
                >
                    <iframe
                        ref={iframeRef}
                        key={`${url}-${reloadKey}`}
                        src={url}
                        title="Page preview"
                        className="border-0 bg-white"
                        style={{
                            width: viewport,
                            height: PREVIEW_HEIGHT,
                            transform: `scale(${scale})`,
                            transformOrigin: 'top left',
                        }}
                        onLoad={applyTokens}
                    />
                </div>
            </div>
        </div>
    );
}
