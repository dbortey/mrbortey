import { Head, Link } from '@inertiajs/react';
import { useEffect, useRef, useState, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import SiteLayout from '../../layouts/SiteLayout';
import { focalPosition, type ImageData } from '../../types';

type Paragraph = {
    text: string;
    emphasis?: string;
};

type Screenshot = {
    src: string;
    width: number;
    height: number;
};

type Project = {
    slug: string;
    title: string;
    cover: ImageData;
    siteUrl: string;
    siteLabel: string;
    linkInline?: boolean;
    role: string;
    roleText: string;
    tldr: Paragraph;
    goals: string[];
    process: Paragraph[];
    screenshots: Screenshot[];
    deliverables: string[];
};

type Template = {
    tldrLabel: string;
    goalsLabel: string;
    processLabel: string;
    deliverablesLabel: string;
    relatedHeading: string;
    backLabel: string;
    zoomLabel: string;
    closeLabel: string;
    lightboxLabel: string;
};

type Props = {
    project: Project;
    related: Project[];
    template: Template;
};

function RichText({ paragraph }: { paragraph: Paragraph }) {
    const { text, emphasis } = paragraph;
    const index = emphasis ? text.indexOf(emphasis) : -1;

    if (!emphasis || index === -1) {
        return <>{text}</>;
    }

    return (
        <>
            {text.slice(0, index)}
            <strong>{emphasis}</strong>
            {text.slice(index + emphasis.length)}
        </>
    );
}

function ZoomIcon() {
    return (
        <svg viewBox="0 0 24 24" width="12" height="12" fill="none" aria-hidden="true">
            <path
                d="M15 3h6v6m0-6-8 8M9 21H3v-6m0 6 8-8"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

function CloseIcon() {
    return (
        <svg viewBox="0 0 24 24" width="24" height="24" fill="none" aria-hidden="true">
            <path d="m6 6 12 12M18 6 6 18" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
        </svg>
    );
}

export default function WorksShow({ project, related, template }: Props) {
    const [lightbox, setLightbox] = useState<string | null>(null);
    const overlayRef = useRef<HTMLDivElement>(null);
    const closeRef = useRef<HTMLButtonElement>(null);
    const openerRef = useRef<HTMLElement | null>(null);

    useEffect(() => {
        setLightbox(null);
    }, [project.slug]);

    useEffect(() => {
        if (!lightbox) {
            return;
        }

        const overlay = overlayRef.current;
        const closeButton = closeRef.current;
        const opener = openerRef.current;
        closeButton?.focus();

        const hidden: HTMLElement[] = [];
        for (const child of Array.from(document.body.children)) {
            if (!(child instanceof HTMLElement) || child === overlay || child.hasAttribute('inert')) {
                continue;
            }
            child.setAttribute('inert', '');
            hidden.push(child);
        }

        function onKeyDown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                setLightbox(null);
            } else if (event.key === 'Tab') {
                event.preventDefault();
                closeButton?.focus();
            }
        }

        document.addEventListener('keydown', onKeyDown);
        return () => {
            document.removeEventListener('keydown', onKeyDown);
            for (const element of hidden) {
                element.removeAttribute('inert');
            }
            if (opener?.isConnected) {
                opener.focus();
            }
        };
    }, [lightbox]);

    function openLightbox(src: string, trigger: HTMLElement) {
        const opener =
            trigger instanceof HTMLImageElement
                ? (trigger.parentElement?.querySelector<HTMLElement>('.case-shot-zoom') ?? null)
                : trigger;
        openerRef.current = opener;
        setLightbox(src);
    }

    return (
        <article className="case-study">
            <Head title={`${project.title} – mrbortey`} />
            <section className="case-hero">
                <div className="case-hero-media" aria-hidden="true">
                    <img
                        className="case-hero-image"
                        src={project.cover.src}
                        alt=""
                        width={1802}
                        height={937}
                        style={{ objectPosition: focalPosition(project.cover) }}
                    />
                </div>

                <div className="case-hero-title-row">
                    <div className="case-hero-title-container">
                        <div className="case-hero-title-wrap">
                            <h1 className="case-title">{project.title}</h1>
                        </div>
                    </div>
                    <div className="case-hero-spacer" aria-hidden="true" />
                </div>
            </section>

            <div className="case-content-wrap">
                <div className="case-content-outer">
                    <div className="case-panel">
                        <div className="case-panel-inner">
                            <div className={`case-content case-content--${project.slug}`}>
                                <a
                                    className={`case-site-link${project.linkInline ? ' case-site-link--inline' : ''}`}
                                    href={project.siteUrl}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                >
                                    <span className="case-site-link-label">{project.siteLabel}</span>
                                </a>

                                <section className="case-card">
                                    <h2 className="case-card-title case-card-title--role">{project.role}</h2>
                                    <p className="case-body">{project.roleText}</p>
                                </section>

                                <section className="case-card">
                                    <h2 className="case-card-title case-card-title--standard">{template.tldrLabel}</h2>
                                    <p className="case-body case-body--tldr">
                                        <RichText paragraph={project.tldr} />
                                    </p>
                                </section>

                                <section className="case-card">
                                    <h2 className="case-card-title case-card-title--standard">{template.goalsLabel}</h2>
                                    <div className="case-list case-list--spaced">
                                        {project.goals.map((goal) => (
                                            <p key={goal} className="case-body case-list-item">
                                                {goal}
                                            </p>
                                        ))}
                                    </div>
                                </section>

                                <section className="case-card">
                                    <h2 className="case-card-title case-card-title--tight">{template.processLabel}</h2>
                                    <div className="case-list case-list--spaced">
                                        {project.process.map((paragraph) => (
                                            <p key={paragraph.text} className="case-body case-list-item">
                                                <RichText paragraph={paragraph} />
                                            </p>
                                        ))}
                                    </div>
                                </section>

                                <div className="case-shots">
                                    {project.screenshots.map((shot) => (
                                        <figure key={shot.src} className="case-shot">
                                            <img
                                                className="case-shot-image"
                                                src={shot.src}
                                                width={shot.width}
                                                height={shot.height}
                                                alt=""
                                                loading="lazy"
                                                onClick={(event) => openLightbox(shot.src, event.currentTarget)}
                                            />
                                            <button
                                                type="button"
                                                className="case-shot-zoom"
                                                aria-label={template.zoomLabel}
                                                onClick={(event) => openLightbox(shot.src, event.currentTarget)}
                                            >
                                                <ZoomIcon />
                                            </button>
                                        </figure>
                                    ))}
                                </div>

                                <section className="case-card">
                                    <h2 className="case-card-title case-card-title--standard">
                                        {template.deliverablesLabel}
                                    </h2>
                                    <div className="case-list">
                                        {project.deliverables.map((item) => (
                                            <p key={item} className="case-body case-list-item">
                                                {item}
                                            </p>
                                        ))}
                                    </div>
                                </section>
                            </div>
                        </div>
                    </div>
                </div>

                <section className="case-related">
                    <div className="case-related-heading-row">
                        <h2 className="case-related-heading">{template.relatedHeading}</h2>
                    </div>

                    <div className="case-related-loop">
                        <div className="case-related-grid">
                            {related.map((item) => (
                                <article key={item.slug} className="case-related-item">
                                    <div className="case-related-card">
                                        <Link
                                            href={`/works/${item.slug}`}
                                            className="case-related-image-link"
                                            tabIndex={-1}
                                            aria-hidden="true"
                                        >
                                            <img
                                                className="case-related-image"
                                                src={item.cover.src}
                                                alt=""
                                                width={1802}
                                                height={937}
                                                loading="lazy"
                                                style={{ objectPosition: focalPosition(item.cover) }}
                                            />
                                        </Link>
                                        <div className="case-related-title-row">
                                            <Link href={`/works/${item.slug}`} className="case-related-title-link">
                                                <h3 className="case-related-title">{item.title}</h3>
                                            </Link>
                                        </div>
                                    </div>
                                </article>
                            ))}
                        </div>
                    </div>
                </section>
            </div>

            <div className="case-back-wrap">
                <Link href="/works" className="case-back">
                    {template.backLabel}
                </Link>
            </div>

            {lightbox &&
                createPortal(
                    <div
                        ref={overlayRef}
                        className="case-lightbox"
                        role="dialog"
                        aria-modal="true"
                        aria-label={template.lightboxLabel}
                        onClick={() => setLightbox(null)}
                    >
                        <button
                            ref={closeRef}
                            type="button"
                            className="case-lightbox-close"
                            aria-label={template.closeLabel}
                            onClick={() => setLightbox(null)}
                        >
                            <CloseIcon />
                        </button>
                        <img
                            className="case-lightbox-image"
                            src={lightbox}
                            alt=""
                            onClick={(event) => event.stopPropagation()}
                        />
                    </div>,
                    document.body,
                )}
        </article>
    );
}

WorksShow.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
