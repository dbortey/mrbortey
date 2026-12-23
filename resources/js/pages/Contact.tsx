import { useForm, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';

export default function Contact() {
    const { data, setData, post, processing, errors, reset } = useForm({
        name: '',
        email: '',
        message: '',
        website: '',
    });
    const { toast } = usePage().flash;

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/contact', {
            onSuccess: () => reset(),
        });
    }

    return (
        <div className="mx-auto max-w-[800px]">
            <h1 className="font-display text-[clamp(2rem,5vw,3.5rem)] uppercase text-surface">Start A-Project</h1>
            <p className="mt-3 text-lg text-surface/85">Tell me about your idea and I&apos;ll get back to you.</p>

            {typeof toast === 'string' && (
                <div
                    role="status"
                    className="mt-4 rounded-xl border-2 border-accent-amber bg-accent-amber/10 p-4 text-surface"
                >
                    {toast}
                </div>
            )}

            <form
                onSubmit={submit}
                className="mt-6 space-y-4 rounded-2xl border-2 border-accent/30 bg-primary-dark/40 p-6 mobile:p-4"
            >
                <div>
                    <label htmlFor="name" className="mb-1 block text-sm text-surface/80">
                        Name
                    </label>
                    <input
                        id="name"
                        type="text"
                        value={data.name}
                        onChange={(e) => setData('name', e.target.value)}
                        className="w-full rounded-xl border-2 border-accent/40 bg-primary px-4 py-2 text-surface outline-none focus:border-accent"
                    />
                    {errors.name && <p className="mt-1 text-sm text-red-300">{errors.name}</p>}
                </div>

                <div>
                    <label htmlFor="email" className="mb-1 block text-sm text-surface/80">
                        Email
                    </label>
                    <input
                        id="email"
                        type="email"
                        value={data.email}
                        onChange={(e) => setData('email', e.target.value)}
                        className="w-full rounded-xl border-2 border-accent/40 bg-primary px-4 py-2 text-surface outline-none focus:border-accent"
                    />
                    {errors.email && <p className="mt-1 text-sm text-red-300">{errors.email}</p>}
                </div>

                <div>
                    <label htmlFor="message" className="mb-1 block text-sm text-surface/80">
                        Message
                    </label>
                    <textarea
                        id="message"
                        rows={5}
                        value={data.message}
                        onChange={(e) => setData('message', e.target.value)}
                        className="w-full rounded-xl border-2 border-accent/40 bg-primary px-4 py-2 text-surface outline-none focus:border-accent"
                    />
                    {errors.message && <p className="mt-1 text-sm text-red-300">{errors.message}</p>}
                </div>

                <input
                    type="text"
                    name="website"
                    value={data.website}
                    onChange={(e) => setData('website', e.target.value)}
                    className="hidden"
                    tabIndex={-1}
                    autoComplete="off"
                    aria-hidden="true"
                />

                <button
                    type="submit"
                    disabled={processing}
                    className="rounded-pill bg-surface px-8 py-3 font-medium text-primary transition-colors hover:bg-accent hover:text-white disabled:opacity-60"
                >
                    {processing ? 'Sending...' : 'Submit'}
                </button>
            </form>

            <div className="mt-6 flex flex-wrap gap-3 text-surface/85">
                <a href="mailto:mrdbortey@gmail.com" className="underline">
                    mrdbortey@gmail.com
                </a>
                <span aria-hidden>&middot;</span>
                <a href="https://wa.me/233552166517" className="underline">
                    WhatsApp +233 552 166 517
                </a>
            </div>
        </div>
    );
}

Contact.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
