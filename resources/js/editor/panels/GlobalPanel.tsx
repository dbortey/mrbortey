import type { SiteDoc } from '../types';

type Props = {
    site: SiteDoc;
    onChange: (site: SiteDoc) => void;
};

const inputClass = 'w-full rounded border border-slate-600 bg-slate-800 px-2 py-1 text-sm text-slate-100';

export default function GlobalPanel({ site, onChange }: Props) {
    function updateNav(index: number, patch: Partial<{ label: string; href: string }>) {
        onChange({
            ...site,
            nav: site.nav.map((item, i) => (i === index ? { ...item, ...patch } : item)),
        });
    }

    function move(index: number, delta: number) {
        const target = index + delta;
        if (target < 0 || target >= site.nav.length) {
            return;
        }
        const nav = [...site.nav];
        const temporary = nav[index];
        nav[index] = nav[target];
        nav[target] = temporary;
        onChange({ ...site, nav });
    }

    function remove(index: number) {
        onChange({ ...site, nav: site.nav.filter((_, i) => i !== index) });
    }

    function updateContact(key: string, value: string) {
        onChange({ ...site, contact: { ...site.contact, [key]: value } });
    }

    return (
        <div className="space-y-5">
            <section className="space-y-2">
                <div className="flex items-center justify-between">
                    <h3 className="text-[11px] font-semibold tracking-wide text-slate-500 uppercase">Navigation</h3>
                    <button
                        type="button"
                        className="rounded border border-slate-600 px-2 py-0.5 text-xs hover:bg-slate-700"
                        onClick={() => onChange({ ...site, nav: [...site.nav, { label: '', href: '/' }] })}
                    >
                        + Add link
                    </button>
                </div>
                {site.nav.map((item, index) => (
                    <div
                        key={index}
                        className="flex items-center gap-1 rounded border border-slate-700 bg-slate-800/40 p-2"
                    >
                        <div className="grid flex-1 grid-cols-2 gap-2">
                            <label className="text-xs text-slate-400">
                                Label
                                <input
                                    className={`mt-1 ${inputClass}`}
                                    value={item.label}
                                    onChange={(event) => updateNav(index, { label: event.target.value })}
                                />
                            </label>
                            <label className="text-xs text-slate-400">
                                Link
                                <input
                                    className={`mt-1 ${inputClass}`}
                                    value={item.href}
                                    onChange={(event) => updateNav(index, { href: event.target.value })}
                                />
                            </label>
                        </div>
                        <button
                            type="button"
                            className="rounded px-1 text-xs hover:bg-slate-700"
                            onClick={() => move(index, -1)}
                            aria-label="Move link up"
                        >
                            ↑
                        </button>
                        <button
                            type="button"
                            className="rounded px-1 text-xs hover:bg-slate-700"
                            onClick={() => move(index, 1)}
                            aria-label="Move link down"
                        >
                            ↓
                        </button>
                        <button
                            type="button"
                            className="rounded px-1 text-xs text-rose-300 hover:bg-slate-700"
                            onClick={() => remove(index)}
                            aria-label="Remove link"
                        >
                            ✕
                        </button>
                    </div>
                ))}
            </section>

            <section className="space-y-2">
                <h3 className="text-[11px] font-semibold tracking-wide text-slate-500 uppercase">Contact</h3>
                <label className="block text-xs text-slate-400">
                    WhatsApp number
                    <input
                        className={`mt-1 ${inputClass}`}
                        value={site.contact.whatsapp ?? ''}
                        onChange={(event) => updateContact('whatsapp', event.target.value)}
                    />
                </label>
                <label className="block text-xs text-slate-400">
                    WhatsApp tel link
                    <input
                        className={`mt-1 ${inputClass}`}
                        value={site.contact.whatsappTel ?? ''}
                        onChange={(event) => updateContact('whatsappTel', event.target.value)}
                    />
                </label>
            </section>
        </div>
    );
}
