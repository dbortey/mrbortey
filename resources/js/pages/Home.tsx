import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import SkillBar from '../components/SkillBar';
import TechPills from '../components/TechPills';
import SiteLayout from '../layouts/SiteLayout';

type Props = {
    skills: { label: string; value: number }[];
    pills: string[];
    whatsapp: string;
};

export default function Home({ skills, pills, whatsapp }: Props) {
    return (
        <div className="mx-auto max-w-[1216px]">
            <section className="relative overflow-hidden rounded-2xl border border-accent/30 bg-primary-hover/30 p-6 tablet:p-10 mobile:p-4">
                <div className="absolute inset-0 bg-glass-dark" aria-hidden />
                <div className="relative">
                    <h1 className="font-display text-[clamp(2.5rem,8vw,5.5rem)] uppercase leading-none text-surface">
                        David Bortey. Creates Designs
                    </h1>
                    <p className="mt-4 max-w-[560px] text-lg text-surface/90">
                        I design and build beautifully simple things, and I love what I do.
                    </p>

                    <div className="mt-8 grid gap-6 desktop:grid-cols-[1fr_320px] mobile:gap-4">
                        <div className="space-y-4">
                            <div className="space-y-3">
                                {skills.map((skill) => (
                                    <SkillBar key={skill.label} {...skill} />
                                ))}
                            </div>
                            <TechPills pills={pills} />
                            <blockquote className="border-l-4 border-accent-amber pl-4 text-surface/85 italic">
                                &ldquo;Keep it simple but significant&rdquo; &mdash; Don Draper, Mad Men
                            </blockquote>
                        </div>

                        <aside className="rounded-xl border-2 border-accent bg-primary-dark/60 p-4 text-center">
                            <div className="flex aspect-[4/5] w-full items-center justify-center rounded-lg border-2 border-surface/20 bg-primary font-display text-6xl text-surface/70">
                                DB
                            </div>
                            <p className="mt-3 font-display text-3xl uppercase text-surface">David</p>
                            <p className="text-surface/80">Design Engineer</p>
                            <span className="mt-2 inline-block rounded-pill bg-accent px-4 py-1 text-sm text-white">
                                AI-Powered
                            </span>
                        </aside>
                    </div>

                    <div className="mt-8 flex flex-wrap gap-3">
                        <Link href="/works" className="rounded-pill bg-surface px-6 py-3 font-medium text-primary">
                            See My Designs
                        </Link>
                        <Link
                            href="/contact"
                            className="rounded-pill border-2 border-surface px-6 py-3 text-surface transition-colors hover:bg-surface hover:text-primary"
                        >
                            Start A-Project
                        </Link>
                    </div>

                    <div className="mt-8 grid gap-4 desktop:grid-cols-2">
                        <div className="rounded-xl border-2 border-accent/50 bg-glass-dark p-5">
                            <h2 className="font-display text-xl uppercase text-surface">Mail Me</h2>
                            <a href="mailto:mrdbortey@gmail.com" className="mt-2 block text-surface/85 underline">
                                mrdbortey@gmail.com
                            </a>
                        </div>
                        <div className="rounded-xl border-2 border-accent/50 bg-glass-dark p-5">
                            <h2 className="font-display text-xl uppercase text-surface">WhatsApp Me</h2>
                            <a
                                href={`https://wa.me/${whatsapp.replace(/[^0-9]/g, '')}`}
                                className="mt-2 block text-surface/85 underline"
                            >
                                {whatsapp}
                            </a>
                        </div>
                    </div>
                </div>
            </section>
        </div>
    );
}

Home.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
