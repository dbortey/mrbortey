import { asRecord, defaultItem } from '../content';
import type { FieldItem, FieldSchema } from '../types';
import FieldRenderer, { HighlightParagraphField } from './FieldRenderer';
import ImageField from './ImageField';

type Props = {
    field: FieldSchema;
    value: unknown;
    onChange: (value: unknown) => void;
};

function ItemEditor({
    item,
    value,
    onChange,
}: {
    item: FieldItem;
    value: unknown;
    onChange: (value: unknown) => void;
}) {
    if (item.kind === 'string') {
        return (
            <input
                className="w-full rounded border border-slate-600 bg-slate-800 px-2 py-1 text-sm text-slate-100"
                value={typeof value === 'string' ? value : ''}
                onChange={(event) => onChange(event.target.value)}
            />
        );
    }
    if (item.kind === 'image') {
        return (
            <ImageField
                field={{ key: '', label: '', kind: 'image', alt: item.alt, focal: item.focal, dims: item.dims }}
                value={value}
                onChange={onChange}
            />
        );
    }
    if (item.kind === 'highlight-paragraph') {
        return <HighlightParagraphField value={value} onChange={onChange} />;
    }

    const object = asRecord(value);
    return (
        <div className="space-y-3">
            {(item.fields ?? []).map((child) => (
                <label key={child.key} className="block text-xs text-slate-400">
                    <span className="mb-1 block">{child.label}</span>
                    <FieldRenderer
                        field={child}
                        value={object[child.key]}
                        onChange={(next) => onChange({ ...object, [child.key]: next })}
                    />
                </label>
            ))}
        </div>
    );
}

export default function ListField({ field, value, onChange }: Props) {
    const items: unknown[] = Array.isArray(value) ? value : [];
    const item: FieldItem = field.item ?? { fields: [] };

    function update(index: number, next: unknown) {
        const copy = [...items];
        copy[index] = next;
        onChange(copy);
    }

    function remove(index: number) {
        onChange(items.filter((_, i) => i !== index));
    }

    function move(index: number, delta: number) {
        const target = index + delta;
        if (target < 0 || target >= items.length) {
            return;
        }
        const copy = [...items];
        const temporary = copy[index];
        copy[index] = copy[target];
        copy[target] = temporary;
        onChange(copy);
    }

    return (
        <div className="space-y-2">
            {items.map((entry, index) => (
                <div key={index} className="rounded border border-slate-700 bg-slate-800/50 p-2">
                    <div className="mb-2 flex items-center justify-between text-xs text-slate-400">
                        <span>#{index + 1}</span>
                        <div className="flex gap-1">
                            <button
                                type="button"
                                className="rounded px-1.5 hover:bg-slate-700"
                                onClick={() => move(index, -1)}
                                aria-label="Move item up"
                            >
                                ↑
                            </button>
                            <button
                                type="button"
                                className="rounded px-1.5 hover:bg-slate-700"
                                onClick={() => move(index, 1)}
                                aria-label="Move item down"
                            >
                                ↓
                            </button>
                            <button
                                type="button"
                                className="rounded px-1.5 text-rose-300 hover:bg-slate-700"
                                onClick={() => remove(index)}
                                aria-label="Remove item"
                            >
                                ✕
                            </button>
                        </div>
                    </div>
                    <ItemEditor item={item} value={entry} onChange={(next) => update(index, next)} />
                </div>
            ))}
            <button
                type="button"
                className="rounded border border-dashed border-slate-600 px-2 py-1 text-xs hover:bg-slate-800"
                onClick={() => onChange([...items, defaultItem(item)])}
            >
                + Add
            </button>
        </div>
    );
}
