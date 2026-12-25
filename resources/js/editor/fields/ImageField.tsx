import type { ChangeEvent, MouseEvent } from 'react';
import { asRecord, setField } from '../content';
import { useEditorContext } from '../context';
import type { FieldSchema } from '../types';

type Props = {
    field: FieldSchema;
    value: unknown;
    onChange: (value: unknown) => void;
};

const inputClass = 'w-full rounded border border-slate-600 bg-slate-800 px-2 py-1 text-sm text-slate-100';

function loadDimensions(src: string): Promise<{ width: number; height: number } | null> {
    return new Promise((resolve) => {
        const image = new Image();
        image.onload = () => resolve({ width: image.naturalWidth, height: image.naturalHeight });
        image.onerror = () => resolve(null);
        image.src = src;
    });
}

export default function ImageField({ field, value, onChange }: Props) {
    const { api, media, onMediaAdded } = useEditorContext();
    const image = asRecord(value);
    const src = typeof image.src === 'string' ? image.src : '';
    const alt = typeof image.alt === 'string' ? image.alt : '';
    const focalX = typeof image.focalX === 'number' ? image.focalX : undefined;
    const focalY = typeof image.focalY === 'number' ? image.focalY : undefined;
    const width = typeof image.width === 'number' ? image.width : 0;
    const height = typeof image.height === 'number' ? image.height : 0;
    const showAlt = field.alt !== false;
    const focal = Boolean(field.focal);
    const dims = Boolean(field.dims);

    async function applySource(nextSrc: string) {
        let next = setField(image, 'src', nextSrc);
        if (dims && nextSrc) {
            const size = await loadDimensions(nextSrc);
            if (size) {
                next = { ...next, width: size.width, height: size.height };
            }
        }
        onChange(next);
    }

    async function handleFile(event: ChangeEvent<HTMLInputElement>) {
        const file = event.target.files?.[0];
        event.target.value = '';
        if (!file) {
            return;
        }
        const previewUrl = URL.createObjectURL(file);
        const size = await loadDimensions(previewUrl);
        URL.revokeObjectURL(previewUrl);
        const uploaded = await api.uploadMedia(file, size?.width ?? 0, size?.height ?? 0);
        onMediaAdded(uploaded.src);
        let next = setField(image, 'src', uploaded.src);
        if (dims && size) {
            next = { ...next, width: size.width, height: size.height };
        }
        onChange(next);
    }

    function handleFocalClick(event: MouseEvent<HTMLDivElement>) {
        const rect = event.currentTarget.getBoundingClientRect();
        const x = Math.round(((event.clientX - rect.left) / rect.width) * 100);
        const y = Math.round(((event.clientY - rect.top) / rect.height) * 100);
        onChange({
            ...image,
            focalX: Math.max(0, Math.min(100, x)),
            focalY: Math.max(0, Math.min(100, y)),
        });
    }

    const options = src && !media.includes(src) ? [src, ...media] : media;

    return (
        <div className="space-y-2">
            <div className="flex items-start gap-3">
                <div
                    className={`relative h-20 w-28 shrink-0 overflow-hidden rounded border border-slate-600 bg-slate-800 ${
                        focal ? 'cursor-crosshair' : ''
                    }`}
                    onClick={focal ? handleFocalClick : undefined}
                    title={focal ? 'Click to set the focal point' : undefined}
                >
                    {src ? (
                        <img
                            src={src}
                            alt=""
                            className="h-full w-full object-cover"
                            style={
                                focalX !== undefined && focalY !== undefined
                                    ? { objectPosition: `${focalX}% ${focalY}%` }
                                    : undefined
                            }
                        />
                    ) : (
                        <span className="flex h-full items-center justify-center text-xs text-slate-500">No image</span>
                    )}
                    {focal && focalX !== undefined && focalY !== undefined && (
                        <span
                            className="pointer-events-none absolute h-2 w-2 -translate-x-1/2 -translate-y-1/2 rounded-full bg-violet-400"
                            style={{ left: `${focalX}%`, top: `${focalY}%` }}
                        />
                    )}
                </div>
                <div className="min-w-0 flex-1 space-y-2">
                    <select
                        className={inputClass}
                        value={src}
                        onChange={(event) => void applySource(event.target.value)}
                    >
                        <option value="">Choose an image…</option>
                        {options.map((option) => (
                            <option key={option} value={option}>
                                {option}
                            </option>
                        ))}
                    </select>
                    <div className="flex items-center gap-2">
                        <input
                            className="w-full rounded border border-slate-600 bg-slate-800 px-2 py-1 text-xs text-slate-100"
                            value={src}
                            onChange={(event) => onChange(setField(image, 'src', event.target.value))}
                            placeholder="/images/…"
                        />
                        <label className="shrink-0 cursor-pointer rounded border border-slate-600 px-2 py-1 text-xs hover:bg-slate-700">
                            Upload
                            <input type="file" accept="image/*" className="hidden" onChange={handleFile} />
                        </label>
                    </div>
                </div>
            </div>
            {showAlt && (
                <label className="block text-xs text-slate-400">
                    Alt text
                    <input
                        className="mt-1 w-full rounded border border-slate-600 bg-slate-800 px-2 py-1 text-sm text-slate-100"
                        value={alt}
                        onChange={(event) => onChange(setField(image, 'alt', event.target.value))}
                    />
                </label>
            )}
            {focal && (
                <p className="text-xs text-slate-500">
                    Focal point:{' '}
                    {focalX !== undefined && focalY !== undefined
                        ? `click the preview to change it (${focalX}%, ${focalY}%)`
                        : 'click the preview to set object-position'}
                    .
                </p>
            )}
            {dims && (
                <p className="text-xs text-slate-500">
                    Dimensions: {width} × {height}
                </p>
            )}
        </div>
    );
}
