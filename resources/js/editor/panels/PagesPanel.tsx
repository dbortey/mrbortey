import { useEffect, useState } from 'react';
import { asRecord, moveSectionWithinSlot, pageSections, pageSlots, slotForType } from '../content';
import FieldRenderer from '../fields/FieldRenderer';
import type { PageDoc, Schema, SectionDoc, SectionSchema } from '../types';

type Props = {
    schema: Schema;
    pages: Record<string, PageDoc>;
    pageName: string;
    onPageChange: (name: string) => void;
    onChange: (name: string, doc: PageDoc) => void;
};

const inputClass = 'w-full rounded border border-slate-600 bg-slate-800 px-2 py-1 text-sm text-slate-100';
const labelClass = 'block text-xs text-slate-400';

function SectionRow({
    definition,
    section,
    active,
    onSelect,
    onMove,
    onToggle,
    onVariant,
}: {
    definition: SectionSchema | undefined;
    section: SectionDoc;
    active: boolean;
    onSelect: () => void;
    onMove: (delta: number) => void;
    onToggle: () => void;
    onVariant: (variant: string) => void;
}) {
    const variants = definition?.variants ?? ['default'];

    return (
        <div
            className={`flex items-center gap-1 rounded border px-2 py-1 ${
                active ? 'border-violet-400 bg-violet-500/10' : 'border-slate-700 bg-slate-800/40'
            }`}
        >
            <input
                type="checkbox"
                className="h-4 w-4"
                checked={section.visible}
                onChange={onToggle}
                title="Visible"
                aria-label={`Toggle ${definition?.label ?? section.type} visibility`}
            />
            <button type="button" className="flex-1 truncate text-left text-sm" onClick={onSelect}>
                {definition?.label ?? section.type}
                {!section.visible && <span className="ml-2 text-xs text-slate-500">(hidden)</span>}
            </button>
            {variants.length > 1 && (
                <select
                    className="rounded border border-slate-600 bg-slate-800 px-1 text-xs"
                    value={section.variant ?? variants[0]}
                    onChange={(event) => onVariant(event.target.value)}
                >
                    {variants.map((variant) => (
                        <option key={variant} value={variant}>
                            {variant}
                        </option>
                    ))}
                </select>
            )}
            <button
                type="button"
                className="rounded px-1 text-xs hover:bg-slate-700"
                onClick={() => onMove(-1)}
                aria-label="Move section up"
            >
                ↑
            </button>
            <button
                type="button"
                className="rounded px-1 text-xs hover:bg-slate-700"
                onClick={() => onMove(1)}
                aria-label="Move section down"
            >
                ↓
            </button>
        </div>
    );
}

export default function PagesPanel({ schema, pages, pageName, onPageChange, onChange }: Props) {
    const [selected, setSelected] = useState(0);
    const pageSchema = schema.pages[pageName];
    const page = pages[pageName] ?? {};

    useEffect(() => {
        setSelected(0);
    }, [pageName]);

    if (!pageSchema) {
        return <p className="text-xs text-slate-400">No pages in the schema.</p>;
    }

    const sections = pageSections(page);
    const slots = pageSlots(pageSchema);
    const selectedSection: SectionDoc | undefined = sections[selected];
    const definition = pageSchema.sections.find((entry) => entry.type === selectedSection?.type);

    function update(next: PageDoc) {
        onChange(pageName, next);
    }

    function updateSection(index: number, next: SectionDoc) {
        update({ ...page, sections: sections.map((section, i) => (i === index ? next : section)) });
    }

    return (
        <div className="space-y-4">
            <label className={labelClass}>
                Page
                <select
                    className={`mt-1 ${inputClass}`}
                    value={pageName}
                    onChange={(event) => onPageChange(event.target.value)}
                >
                    {Object.entries(schema.pages).map(([name, entry]) => (
                        <option key={name} value={name}>
                            {entry.label}
                        </option>
                    ))}
                </select>
            </label>

            <label className={labelClass}>
                Tab title
                <input
                    className={`mt-1 ${inputClass}`}
                    value={page.meta?.title ?? ''}
                    onChange={(event) => update({ ...page, meta: { ...page.meta, title: event.target.value } })}
                />
            </label>

            {sections.length === 0 ? (
                <p className="rounded border border-slate-700 bg-slate-800/50 p-3 text-xs text-slate-400">
                    This page has no editable sections.{' '}
                    {pageName === 'works' ? 'The gallery is managed from the Works tab.' : ''}
                </p>
            ) : (
                <>
                    {slots.map((slot) => {
                        const rows = sections
                            .map((section, index) => ({ section, index }))
                            .filter(({ section }) => slotForType(pageSchema, section.type) === slot.key);
                        if (rows.length === 0) {
                            return null;
                        }
                        return (
                            <div key={slot.key} className="space-y-1">
                                {(pageSchema.slots?.length ?? 0) > 0 && (
                                    <h3 className="pt-1 text-[11px] font-semibold tracking-wide text-slate-500 uppercase">
                                        {slot.label}
                                    </h3>
                                )}
                                {rows.map(({ section, index }) => (
                                    <SectionRow
                                        key={`${section.type}-${index}`}
                                        definition={pageSchema.sections.find((entry) => entry.type === section.type)}
                                        section={section}
                                        active={index === selected}
                                        onSelect={() => setSelected(index)}
                                        onMove={(delta) =>
                                            update({
                                                ...page,
                                                sections: moveSectionWithinSlot(sections, pageSchema, index, delta),
                                            })
                                        }
                                        onToggle={() =>
                                            update({
                                                ...page,
                                                sections: sections.map((entry, i) =>
                                                    i === index ? { ...entry, visible: !entry.visible } : entry,
                                                ),
                                            })
                                        }
                                        onVariant={(variant) =>
                                            update({
                                                ...page,
                                                sections: sections.map((entry, i) =>
                                                    i === index ? { ...entry, variant } : entry,
                                                ),
                                            })
                                        }
                                    />
                                ))}
                            </div>
                        );
                    })}

                    {definition && selectedSection && (
                        <div className="space-y-3 rounded border border-slate-700 bg-slate-800/40 p-3">
                            <h3 className="text-sm font-semibold text-slate-200">{definition.label}</h3>
                            {definition.fields.map((field) => {
                                const content = asRecord(selectedSection.content);
                                return (
                                    <label key={field.key} className={labelClass}>
                                        <span className="mb-1 block">{field.label}</span>
                                        <FieldRenderer
                                            field={field}
                                            value={content[field.key]}
                                            onChange={(next) =>
                                                updateSection(selected, {
                                                    ...selectedSection,
                                                    content: { ...content, [field.key]: next },
                                                })
                                            }
                                        />
                                    </label>
                                );
                            })}
                        </div>
                    )}
                </>
            )}
        </div>
    );
}
