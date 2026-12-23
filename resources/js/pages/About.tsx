import type { ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';

type Testimonial = { quote: string; author: string; role: string };
type LinkItem = { label: string; href: string };
type POV = { title: string; body: string };

type Props = {
    bio: string;
    services: string;
    expertise: string[];
    testimonials: Testimonial[];
    pov: POV[];
    links: LinkItem[];
};

export default function About({ bio, services, expertise, testimonials, pov, links }: Props) {
    return (
        <div className="mx-auto max-w-[1216px] space-y-10">
            <section>
                <h1 className="font-display text-[clamp(2rem,5vw,3.5rem)] uppercase text-surface">Some Context</h1>
                <p className="mt-4 max-w-[800px] text-lg text-surface/90">{bio}</p>
                <p className="mt-3 max-w-[800px] text-surface/80">{services}</p>
            </section>

            <section id="expertise" className="rounded-2xl border-2 border-accent/40 bg-glass-dark p-6 mobile:p-4">
                <h2 className="font-display text-2xl uppercase text-surface">Expertise</h2>
                <ul className="mt-3 flex flex-wrap gap-2">
                    {expertise.map((item) => (
                        <li
                            key={item}
                            className="rounded-pill border border-accent/60 bg-primary-hover/50 px-4 py-1 text-surface/90"
                        >
                            {item}
                        </li>
                    ))}
                </ul>
            </section>

            <section>
                <h2 className="font-display text-2xl uppercase text-surface">Testimonials</h2>
                <div className="mt-4 grid gap-4 desktop:grid-cols-2">
                    {testimonials.map((t) => (
                        <figure key={t.author} className="rounded-xl border-2 border-accent/30 bg-primary-dark/40 p-5">
                            <blockquote className="text-surface/85 italic">&ldquo;{t.quote}&rdquo;</blockquote>
                            <figcaption className="mt-3 text-sm text-surface/70">
                                <span className="font-medium text-surface">{t.author}</span> &middot; {t.role}
                            </figcaption>
                        </figure>
                    ))}
                </div>
            </section>

            <section>
                <h2 className="font-display text-2xl uppercase text-surface">My POV</h2>
                <div className="mt-4 grid gap-4 desktop:grid-cols-3">
                    {pov.map((item) => (
                        <div key={item.title} className="rounded-xl border-2 border-accent/30 bg-primary-dark/40 p-5">
                            <h3 className="font-display text-lg uppercase text-accent-amber">{item.title}</h3>
                            <p className="mt-2 text-surface/85">{item.body}</p>
                        </div>
                    ))}
                </div>
            </section>

            <section className="flex flex-wrap gap-3">
                {links.map((link) => (
                    <a
                        key={link.label}
                        href={link.href}
                        target="_blank"
                        rel="noreferrer"
                        className="rounded-pill border-2 border-surface px-6 py-2 text-surface transition-colors hover:bg-surface hover:text-primary"
                    >
                        {link.label}
                    </a>
                ))}
            </section>
        </div>
    );
}

About.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
