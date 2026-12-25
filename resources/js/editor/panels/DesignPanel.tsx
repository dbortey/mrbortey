import type { Schema } from '../types';

type Props = {
    schema: Schema;
    tokens: Record<string, string>;
    onChange: (tokens: Record<string, string>) => void;
};

const inputClass = 'w-full rounded border border-slate-600 bg-slate-800 px-2 py-1 text-sm text-slate-100';

function colorValue(value: string): string {
    const trimmed = value.trim();
    if (/^#[0-9a-fA-F]{6}$/.test(trimmed)) {
        return trimmed.toLowerCase();
    }
    if (/^#[0-9a-fA-F]{3}$/.test(trimmed)) {
        const expanded = trimmed
            .slice(1)
            .split('')
            .map((character) => character + character)
            .join('');
        return `#${expanded}`.toLowerCase();
    }
    return '#000000';
}

export default function DesignPanel({ schema, tokens, onChange }: Props) {
    function update(name: string, value: string) {
        onChange({ ...tokens, [name]: value });
    }

    return (
        <div className="space-y-4">
            {schema.tokens.groups.map((group) => (
                <section key={group.label} className="space-y-2">
                    <h3 className="text-[11px] font-semibold tracking-wide text-slate-500 uppercase">{group.label}</h3>
                    {group.tokens.map((token) => {
                        const value = tokens[token.name] ?? '';
                        return (
                            <label key={token.name} className="block text-xs text-slate-400">
                                <span className="mb-1 flex items-center justify-between">
                                    <span>{token.label}</span>
                                    <span className="font-mono text-[10px] text-slate-600">{token.name}</span>
                                </span>
                                {token.kind === 'color' ? (
                                    <span className="flex items-center gap-2">
                                        <input
                                            type="color"
                                            className="h-8 w-10 shrink-0 rounded border border-slate-600 bg-slate-800"
                                            value={colorValue(value)}
                                            onChange={(event) => update(token.name, event.target.value)}
                                            aria-label={`${token.label} color`}
                                        />
                                        <input
                                            className={inputClass}
                                            value={value}
                                            onChange={(event) => update(token.name, event.target.value)}
                                        />
                                    </span>
                                ) : token.kind === 'font-family' ? (
                                    <select
                                        className={inputClass}
                                        value={value}
                                        onChange={(event) => update(token.name, event.target.value)}
                                    >
                                        {(token.options ?? []).map((option) => (
                                            <option key={option} value={option}>
                                                {option}
                                            </option>
                                        ))}
                                    </select>
                                ) : (
                                    <input
                                        className={inputClass}
                                        value={value}
                                        onChange={(event) => update(token.name, event.target.value)}
                                    />
                                )}
                            </label>
                        );
                    })}
                </section>
            ))}
        </div>
    );
}
