import { Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import SiteLayout from '../../layouts/SiteLayout';

type Project = {
    slug: string;
    title: string;
    cover: string;
};

type Props = {
    meta: { title: string };
    projects: Project[];
};

export default function WorksIndex({ meta, projects }: Props) {
    return (
        <section className="works">
            <Head title={meta.title} />
            <div className="works-loop">
                <div className="works-grid">
                    {projects.map((project) => (
                        <article key={project.slug} className="work-item">
                            <div className="work-card">
                                <Link
                                    href={`/works/${project.slug}`}
                                    className="work-image-link"
                                    tabIndex={-1}
                                    aria-hidden="true"
                                >
                                    <img
                                        className="work-image"
                                        src={project.cover}
                                        alt=""
                                        width={1802}
                                        height={937}
                                        loading="lazy"
                                    />
                                </Link>
                                <div className="work-title-row">
                                    <Link href={`/works/${project.slug}`} className="work-title-link">
                                        <h2 className="work-title">{project.title}</h2>
                                    </Link>
                                </div>
                            </div>
                        </article>
                    ))}
                </div>
            </div>
        </section>
    );
}

WorksIndex.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
