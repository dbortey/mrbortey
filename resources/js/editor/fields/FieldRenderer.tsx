import type { FieldSchema } from '../types';
import { asRecord, highlightError } from '../content';
import ImageField from './ImageField';
import ListField from './ListField';

export type FieldProps = {
    field: FieldSchema;
    value: unknown;
    onChange: (value: unknown) => void;
};

const inputClass = 'w-full rounded border border-slate-600 bg-slate-800 px-2 py-1 text-sm text-slate-100';

export function HighlightParagraphField({ value, onChange }: { value: unknown; onChange: (value: unknown) => void }) {
    const paragraph = asRecord(value);
    const text = typeof paragraph.text === 'string' ? paragraph.text : '';
    const emphasis = typeof paragraph.emphasis === 'string' ? paragraph.emphasis : '';
    const error = highlightError(value);

    return (
        <div className="space-y-2">
            <textarea
                className={inputClass}
                rows={3}
                value={text}
                placeholder="Text"
                onChange={(event) => onChange({ ...paragraph, text: event.target.value })}
            />
            <input
                className={inputClass}
                value={emphasis}
                placeholder="Highlighted substring (optional)"
                onChange={(event) => onChange({ ...paragraph, emphasis: event.target.value })}
            />
            {error && <p className="text-xs text-amber-400">{error}</p>}
        </div>
    );
}

export default function FieldRenderer({ field, value, onChange }: FieldProps) {
    switch (field.kind) {
        case 'text':
            return (
                <input
                    className={inputClass}
                    type="text"
                    value={typeof value === 'string' ? value : ''}
                    onChange={(event) => onChange(event.target.value)}
                />
            );
        case 'textarea':
            return (
                <textarea
                    className={inputClass}
                    rows={3}
                    value={typeof value === 'string' ? value : ''}
                    onChange={(event) => onChange(event.target.value)}
                />
            );
        case 'url':
            return (
                <input
                    className={inputClass}
                    type="text"
                    value={typeof value === 'string' ? value : ''}
                    placeholder="/path, https://…, tel:…"
                    onChange={(event) => onChange(event.target.value)}
                />
            );
        case 'number': {
            const numeric = typeof value === 'number' ? value : Number(value ?? 0);
            return (
                <input
                    className={inputClass}
                    type="number"
                    min={field.min}
                    max={field.max}
                    value={Number.isFinite(numeric) ? numeric : 0}
                    onChange={(event) => onChange(event.target.value === '' ? 0 : Number(event.target.value))}
                />
            );
        }
        case 'boolean':
            return (
                <input
                    type="checkbox"
                    className="h-4 w-4"
                    checked={Boolean(value)}
                    onChange={(event) => onChange(event.target.checked)}
                />
            );
        case 'select': {
            const current = typeof value === 'string' ? value : '';
            return (
                <select className={inputClass} value={current} onChange={(event) => onChange(event.target.value)}>
                    {(field.options ?? []).map((option) => (
                        <option key={option.value} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
            );
        }
        case 'highlight-paragraph':
            return <HighlightParagraphField value={value} onChange={onChange} />;
        case 'image':
            return <ImageField field={field} value={value} onChange={onChange} />;
        case 'group': {
            const group = asRecord(value);
            return (
                <div className="space-y-3 rounded border border-slate-700 p-3">
                    {(field.fields ?? []).map((child) => (
                        <label key={child.key} className="block text-xs text-slate-400">
                            <span className="mb-1 block">{child.label}</span>
                            <FieldRenderer
                                field={child}
                                value={group[child.key]}
                                onChange={(next) => onChange({ ...group, [child.key]: next })}
                            />
                        </label>
                    ))}
                </div>
            );
        }
        case 'list':
            return <ListField field={field} value={value} onChange={onChange} />;
        default:
            return <p className="text-xs text-amber-400">Unsupported field kind: {field.kind}</p>;
    }
}
