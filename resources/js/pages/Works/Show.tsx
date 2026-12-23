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
    body: string;
};

export default function WorksShow({ project }: { project: Project }) {
    return (
        <article className="mx-auto max-w-[800px]">
            <Link href="/works" className="text-sm text-accent hover:underline">
                &larr; All works
            </Link>

            <h1 className="mt-4 font-display text-[clamp(2rem,5vw,3.5rem)] uppercase text-surface break-words">
                {project.title}
            </h1>

            <div className="mt-3 flex flex-wrap gap-2 text-sm text-surface/80">
                <span className="rounded-pill border border-accent/50 px-3 py-1">{project.year}</span>
                {project.role.map((role) => (
                    <span key={role} className="rounded-pill border border-accent/50 px-3 py-1">
                        {role}
                    </span>
                ))}
                {project.tools.map((tool) => (
                    <span key={tool} className="rounded-pill bg-primary-hover/60 px-3 py-1">
                        {tool}
                    </span>
                ))}
            </div>

            {project.cover && (
                <img
                    src={project.cover}
                    alt={project.title}
                    className="mt-6 w-full rounded-xl border-2 border-accent/30"
                />
            )}

            <div
                className="prose prose-invert mt-6 max-w-none prose-headings:font-display prose-headings:uppercase prose-a:text-accent"
                dangerouslySetInnerHTML={{ __html: project.body }}
            />
        </article>
    );
}

WorksShow.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
