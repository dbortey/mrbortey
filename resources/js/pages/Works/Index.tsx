import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import SiteLayout from '../../layouts/SiteLayout';

type Project = {
    slug: string;
    title: string;
    year: string;
    role: string[];
    tools: string[];
    cover: string;
    summary: string;
};

export default function WorksIndex({ projects }: { projects: Project[] }) {
    return (
        <div className="mx-auto max-w-[1216px]">
            <h1 className="font-display text-[clamp(2rem,5vw,3.5rem)] uppercase text-surface">My Works</h1>

            <div className="mt-6 grid gap-6 above-mobile:grid-cols-2 desktop:grid-cols-3">
                {projects.map((project) => (
                    <Link
                        key={project.slug}
                        href={`/works/${project.slug}`}
                        className="group overflow-hidden rounded-xl border-2 border-accent/30 bg-primary-dark/40 transition-transform hover:-translate-y-1"
                    >
                        {project.cover ? (
                            <img
                                src={project.cover}
                                alt={project.title}
                                className="aspect-[16/10] w-full object-cover"
                                onError={(e) => {
                                    (e.target as HTMLImageElement).style.display = 'none';
                                }}
                            />
                        ) : (
                            <div className="flex aspect-[16/10] w-full items-center justify-center bg-primary-hover/50 font-display text-2xl text-surface/50">
                                {project.title.slice(0, 2).toUpperCase()}
                            </div>
                        )}
                        <div className="p-4">
                            <div className="flex items-baseline justify-between gap-2">
                                <h2 className="font-display text-lg uppercase text-surface break-words">
                                    {project.title}
                                </h2>
                                <span className="shrink-0 text-sm text-surface/60">{project.year}</span>
                            </div>
                            <p className="mt-1 text-sm text-surface/75">{project.summary}</p>
                        </div>
                    </Link>
                ))}
            </div>
        </div>
    );
}

WorksIndex.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
