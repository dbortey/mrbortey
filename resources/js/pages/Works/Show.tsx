import { Link } from '@inertiajs/react';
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

type Stat = {
    value: string;
    label: string;
};

type Project = {
    slug: string;
    title: string;
    cover: ImageData;
    showcase?: ImageData[] | null;
    siteUrl: string;
    siteLabel: string;
    role: string;
    roleText: string;
    tldr: Paragraph;
    stats?: Stat[];
    goals: string[];
    process: Paragraph[];
    screenshots: Screenshot[];
    deliverables: string[];
    stack?: string[];
    timeline?: string;
    figmaUrl?: string;
};

type Template = {
    tldrLabel: string;
    goalsLabel: string;
    overviewLabel: string;
    detailsLabel: string;
    roleLabel: string;
    processLabel: string;
    deliverablesLabel: string;
    stackLabel: string;
    timelineLabel: string;
    liveLabel: string;
    figmaLabel: string;
    relatedHeading: string;
    backLabel: string;
    zoomLabel: string;
    prevLabel: string;
    nextLabel: string;
    slideLabel: string;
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

function itemText(value: string): string {
    return value.replace(/^[\s\-–—]+/, '');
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

function ChevronIcon({ direction }: { direction: 'prev' | 'next' }) {
    return (
        <svg viewBox="0 0 24 24" width="18" height="18" fill="none" aria-hidden="true">
            <path
                d={direction === 'prev' ? 'm15 5-7 7 7 7' : 'm9 5 7 7-7 7'}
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

type SliderLabels = {
    prev: string;
    next: string;
    slide: string;
    zoom: string;
};

function ImageSlider({
    slides,
    labels,
    onOpen,
    className,
}: {
    slides: ImageData[];
    labels: SliderLabels;
    onOpen: (src: string, trigger: HTMLElement) => void;
    className?: string;
}) {
    const [active, setActive] = useState(0);
    const trackRef = useRef<HTMLDivElement>(null);

    if (slides.length === 0) {
        return null;
    }

    const current = Math.min(active, slides.length - 1);

    function goTo(target: number) {
        const track = trackRef.current;
        const next = Math.min(Math.max(target, 0), slides.length - 1);
        if (!track) {
            return;
        }
        track.scrollTo({ left: track.clientWidth * next, behavior: 'smooth' });
        setActive(next);
    }

    function sync() {
        const track = trackRef.current;
        if (!track || track.clientWidth === 0) {
            return;
        }
        setActive(Math.min(Math.max(Math.round(track.scrollLeft / track.clientWidth), 0), slides.length - 1));
    }

    return (
        <div className={`case-slider${className ? ` ${className}` : ''}`}>
            <div className="case-slider-track" ref={trackRef} onScroll={sync}>
                {slides.map((image, index) => (
                    <div className="case-slider-slide" key={`${image.src}-${index}`}>
                        <img
                            className="case-slider-image"
                            src={image.src}
                            alt={image.alt ?? ''}
                            width={image.width}
                            height={image.height}
                            style={{ objectPosition: focalPosition(image) }}
                            onClick={(event) => onOpen(image.src, event.currentTarget)}
                        />
                    </div>
                ))}
            </div>
            {slides.length > 1 && (
                <>
                    <button
                        type="button"
                        className="case-slider-nav case-slider-nav--prev"
                        aria-label={labels.prev}
                        disabled={current === 0}
                        onClick={() => goTo(current - 1)}
                    >
                        <ChevronIcon direction="prev" />
                    </button>
                    <button
                        type="button"
                        className="case-slider-nav case-slider-nav--next"
                        aria-label={labels.next}
                        disabled={current === slides.length - 1}
                        onClick={() => goTo(current + 1)}
                    >
                        <ChevronIcon direction="next" />
                    </button>
                    <div className="case-slider-dots">
                        {slides.map((image, index) => (
                            <button
                                key={`${image.src}-dot-${index}`}
                                type="button"
                                className="case-slider-dot"
                                aria-label={`${labels.slide} ${index + 1}`}
                                aria-current={current === index ? 'true' : undefined}
                                onClick={() => goTo(index)}
                            />
                        ))}
                    </div>
                </>
            )}
            <button
                type="button"
                className="case-shot-zoom"
                aria-label={labels.zoom}
                onClick={(event) => onOpen(slides[current].src, event.currentTarget)}
            >
                <ZoomIcon />
            </button>
        </div>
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
                ? (trigger.closest('.case-slider')?.querySelector<HTMLElement>('.case-shot-zoom') ?? null)
                : trigger;
        openerRef.current = opener;
        setLightbox(src);
    }

    const stats = project.stats ?? [];
    const primaryStat = stats[0];
    const secondaryStats = stats.slice(1);
    const showcaseSlides = (project.showcase ?? []).filter((image) => image.src);
    const slides = showcaseSlides.length > 0 ? showcaseSlides : [project.cover];
    const stack = project.stack ?? [];
    const sliderLabels: SliderLabels = {
        prev: template.prevLabel,
        next: template.nextLabel,
        slide: template.slideLabel,
        zoom: template.zoomLabel,
    };

    return (
        <article className="case-study">
            <div className="case-shell">
                <Link href="/works" className="case-back">
                    <span className="case-back-arrow" aria-hidden="true">
                        ←
                    </span>
                    {template.backLabel}
                </Link>
                <header className="case-header">
                    <div className="case-header-copy">
                        <h1 className="case-title">{project.title}</h1>
                        <p className="case-role-line">
                            <span className="case-role">{project.role}</span>
                            <span className="case-role-sep" aria-hidden="true">
                                —
                            </span>
                            <span className="case-role-text">{project.roleText}</span>
                        </p>
                    </div>
                    <div className="case-header-actions">
                        {primaryStat && (
                            <span className="case-metric">
                                <span className="case-metric-value">{primaryStat.value}</span>
                                <span className="case-metric-label">{primaryStat.label}</span>
                            </span>
                        )}
                        <a
                            className="case-action case-action--primary"
                            href={project.siteUrl}
                            target="_blank"
                            rel="noopener noreferrer"
                            aria-label={`${template.liveLabel}: ${project.siteLabel}`}
                        >
                            {template.liveLabel}
                        </a>
                        {project.figmaUrl && (
                            <a
                                className="case-action"
                                href={project.figmaUrl}
                                target="_blank"
                                rel="noopener noreferrer"
                            >
                                {template.figmaLabel}
                            </a>
                        )}
                    </div>
                </header>

                <ImageSlider
                    key={`showcase-${project.slug}`}
                    className="case-showcase"
                    slides={slides}
                    labels={sliderLabels}
                    onOpen={openLightbox}
                />

                {secondaryStats.length > 0 && (
                    <div className="case-stats">
                        {secondaryStats.map((stat) => (
                            <div key={`${stat.value}-${stat.label}`} className="case-stat">
                                <span className="case-stat-value">{stat.value}</span>
                                <span className="case-stat-label">{stat.label}</span>
                            </div>
                        ))}
                    </div>
                )}

                <div className="case-grid">
                    <section className="case-card case-card--details">
                        <h2 className="case-card-heading">{template.detailsLabel}</h2>
                        <dl className="case-details">
                            <div className="case-detail">
                                <dt>{template.roleLabel}</dt>
                                <dd>{project.role}</dd>
                            </div>
                            <div className="case-detail">
                                <dt>{template.deliverablesLabel}</dt>
                                <dd>
                                    <ul className="case-detail-list">
                                        {project.deliverables.map((item) => (
                                            <li key={item}>{itemText(item)}</li>
                                        ))}
                                    </ul>
                                </dd>
                            </div>
                            {stack.length > 0 && (
                                <div className="case-detail">
                                    <dt>{template.stackLabel}</dt>
                                    <dd>
                                        <ul className="case-stack">
                                            {stack.map((item) => (
                                                <li key={item} className="case-stack-pill">
                                                    {item}
                                                </li>
                                            ))}
                                        </ul>
                                    </dd>
                                </div>
                            )}
                            {project.timeline && (
                                <div className="case-detail">
                                    <dt>{template.timelineLabel}</dt>
                                    <dd>{project.timeline}</dd>
                                </div>
                            )}
                        </dl>
                    </section>

                    <section className="case-card case-card--overview">
                        <h2 className="case-card-heading">{template.overviewLabel}</h2>
                        <h3 className="case-card-subheading">{template.tldrLabel}</h3>
                        <p className="case-body case-body--tldr">
                            <RichText paragraph={project.tldr} />
                        </p>
                        <h3 className="case-card-subheading">{template.goalsLabel}</h3>
                        <ul className="case-detail-list">
                            {project.goals.map((goal) => (
                                <li key={goal}>{itemText(goal)}</li>
                            ))}
                        </ul>
                    </section>
                </div>

                <section className="case-card case-card--process">
                    <h2 className="case-card-heading">{template.processLabel}</h2>
                    <div className="case-process">
                        {project.process.map((paragraph) => (
                            <p key={paragraph.text} className="case-body">
                                <RichText paragraph={paragraph} />
                            </p>
                        ))}
                    </div>
                </section>

                <ImageSlider
                    key={`shots-${project.slug}`}
                    className="case-shots"
                    slides={project.screenshots}
                    labels={sliderLabels}
                    onOpen={openLightbox}
                />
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
