import { asRecord, defaultValue, slugify } from '../content';
import FieldRenderer from '../fields/FieldRenderer';
import type { ProjectDoc, Schema } from '../types';

type Props = {
    schema: Schema;
    works: ProjectDoc[];
    onChange: (works: ProjectDoc[]) => void;
    selectedSlug: string | null;
    onSelect: (slug: string) => void;
};

const inputHintClass = 'block text-xs text-slate-400';

function uniqueSlug(base: string, taken: string[]): string {
    const root = base || 'project';
    if (!taken.includes(root)) {
        return root;
    }
    let counter = 2;
    while (taken.includes(`${root}-${counter}`)) {
        counter += 1;
    }
    return `${root}-${counter}`;
}

function newProject(schema: Schema, title: string, taken: string[]): ProjectDoc {
    const project: Record<string, unknown> = {};
    for (const field of schema.works.fields) {
        project[field.key] = defaultValue(field);
    }
    project.slug = uniqueSlug(slugify(title), taken);
    project.title = title;
    return project as ProjectDoc;
}

export default function WorksPanel({ schema, works, onChange, selectedSlug, onSelect }: Props) {
    const selected = works.find((project) => project.slug === selectedSlug) ?? works[0];

    function move(index: number, delta: number) {
        const target = index + delta;
        if (target < 0 || target >= works.length) {
            return;
        }
        const copy = [...works];
        const temporary = copy[index];
        copy[index] = copy[target];
        copy[target] = temporary;
        onChange(copy);
    }

    function add() {
        const title = window.prompt('New project title');
        if (!title || !title.trim()) {
            return;
        }
        const project = newProject(
            schema,
            title.trim(),
            works.map((entry) => entry.slug),
        );
        onChange([...works, project]);
        onSelect(project.slug);
    }

    function duplicate() {
        if (!selected) {
            return;
        }
        const title = `${selected.title} copy`;
        const copy = structuredClone(selected);
        copy.title = title;
        copy.slug = uniqueSlug(
            slugify(title),
            works.map((entry) => entry.slug),
        );
        onChange([...works, copy]);
        onSelect(copy.slug);
    }

    function remove(index: number) {
        const project = works[index];
        if (!project) {
            return;
        }
        if (!window.confirm(`Delete "${project.title}"?`)) {
            return;
        }
        const next = works.filter((_, i) => i !== index);
        onChange(next);
        if (selected?.slug === project.slug) {
            onSelect(next[0]?.slug ?? '');
        }
    }

    function updateSelected(next: ProjectDoc) {
        if (!selected) {
            return;
        }
        onChange(works.map((project) => (project.slug === selected.slug ? next : project)));
    }

    return (
        <div className="space-y-4">
            <div className="flex items-center justify-between">
                <h2 className="text-sm font-semibold text-slate-200">{schema.works.label || 'Works'}</h2>
                <button
                    type="button"
                    className="rounded bg-violet-600 px-2 py-1 text-xs font-medium text-white hover:bg-violet-500"
                    onClick={add}
                >
                    + Add project
                </button>
            </div>

            <ul className="space-y-1">
                {works.map((project, index) => (
                    <li
                        key={project.slug}
                        className={`flex items-center gap-1 rounded border px-2 py-1 ${
                            selected?.slug === project.slug
                                ? 'border-violet-400 bg-violet-500/10'
                                : 'border-slate-700 bg-slate-800/40'
                        }`}
                    >
                        <button
                            type="button"
                            className="flex-1 truncate text-left text-sm"
                            onClick={() => onSelect(project.slug)}
                        >
                            {project.title || '(untitled)'}
                        </button>
                        <button
                            type="button"
                            className="rounded px-1 text-xs hover:bg-slate-700"
                            onClick={() => move(index, -1)}
                            aria-label="Move project up"
                        >
                            ↑
                        </button>
                        <button
                            type="button"
                            className="rounded px-1 text-xs hover:bg-slate-700"
                            onClick={() => move(index, 1)}
                            aria-label="Move project down"
                        >
                            ↓
                        </button>
                        <button
                            type="button"
                            className="rounded px-1 text-xs text-rose-300 hover:bg-slate-700"
                            onClick={() => remove(index)}
                            aria-label="Delete project"
                        >
                            ✕
                        </button>
                    </li>
                ))}
            </ul>

            {selected && (
                <div className="space-y-3 rounded border border-slate-700 bg-slate-800/40 p-3">
                    <div className="flex items-center justify-between">
                        <h3 className="text-sm font-semibold text-slate-200">{selected.title || 'Project'}</h3>
                        <button
                            type="button"
                            className="rounded border border-slate-600 px-2 py-0.5 text-xs hover:bg-slate-700"
                            onClick={duplicate}
                        >
                            Duplicate
                        </button>
                    </div>
                    <p className="text-xs text-slate-500">
                        Slug (fixed): <span className="font-mono text-slate-400">{selected.slug}</span>
                    </p>
                    {schema.works.fields.map((field) => (
                        <label key={field.key} className={inputHintClass}>
                            <span className="mb-1 block">{field.label}</span>
                            <FieldRenderer
                                field={field}
                                value={asRecord(selected)[field.key]}
                                onChange={(next) => updateSelected({ ...selected, [field.key]: next })}
                            />
                        </label>
                    ))}
                </div>
            )}
        </div>
    );
}
