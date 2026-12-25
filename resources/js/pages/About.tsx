import { Head } from '@inertiajs/react';
import { useEffect, useState, Fragment, type ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';

type BioParagraph = { lead: string; text: string };
type Testimonial = { quote: string[]; author: string; role: string };
type Expertise = { slug: string; src: string; alt: string };
type LifeCard = { title: string; body: string };
type Social = { id: string; label: string; value: string; href: string };

type Props = {
    heading: string;
    bio: BioParagraph[];
    testimonials: Testimonial[];
    expertise: Expertise[];
    life: LifeCard[];
    socials: Social[];
};

const autoplayDelay = 3450;

function TestimonialSlider({ items }: { items: Testimonial[] }) {
    const [active, setActive] = useState(0);

    useEffect(() => {
        if (items.length < 2 || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
            return;
        }

        const timer = window.setTimeout(() => {
            setActive((current) => (current + 1) % items.length);
        }, autoplayDelay);

        return () => window.clearTimeout(timer);
    }, [active, items.length]);

    return (
        <div className="testimonials-slider" role="group" aria-roledescription="carousel" aria-label="Testimonials">
            <div className="testimonials-navigation" role="tablist" aria-label="Choose a testimonial">
                {items.map((item, index) => (
                    <button
                        key={item.author}
                        type="button"
                        role="tab"
                        aria-selected={index === active}
                        aria-label={`Show testimonial ${index + 1} of ${items.length}`}
                        className={`testimonials-bullet${index === active ? ' testimonials-bullet--active' : ''}`}
                        onClick={() => setActive(index)}
                    />
                ))}
            </div>
            <div className="testimonials-slides">
                {items.map((item, index) => (
                    <div
                        key={item.author}
                        className={`testimonials-slide${index === active ? ' testimonials-slide--active' : ''}`}
                        style={{ transform: `translateX(${(index - active) * 100}%)` }}
                        aria-hidden={index !== active}
                    >
                        <div className="testimonials-slide-content">
                            <div className="testimonials-slide-inner">
                                <div className="testimonial-stars" aria-hidden="true" />
                                <blockquote className="testimonial-quote">
                                    {item.quote.map((line, lineIndex) => (
                                        <Fragment key={lineIndex}>
                                            {lineIndex > 0 && <br />}
                                            {line}
                                        </Fragment>
                                    ))}
                                </blockquote>
                                <div className="testimonial-author-wrap">
                                    <div className="testimonial-author">
                                        <span className="testimonial-author-name">{item.author}</span>
                                        <span className="testimonial-role">{item.role}</span>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
}

function BadgeNetwork() {
    return (
        <svg viewBox="0 0 24 24" fill="none" className="about-badge about-badge--network" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                d="M17 20h-.2c-1.6802 0-2.5202 0-3.162-.327a3 3 0 0 1-1.311-1.311C12 17.7202 12 16.8802 12 15.2V8.8c0-1.6802 0-2.5202.327-3.162a3 3 0 0 1 1.311-1.311C14.2798 4 15.1198 4 16.8 4h.2m0 16c0 1.1046.8954 2 2 2s2-.8954 2-2-.8954-2-2-2-2 .8954-2 2m0-16c0 1.1046.8954 2 2 2s2-.8954 2-2-.8954-2-2-2-2 .8954-2 2M7 12h10M7 12c0 1.1046-.8954 2-2 2s-2-.8954-2-2 .8954-2 2-2 2 .8954 2 2m10 0c0 1.1046.8954 2 2 2s2-.8954 2-2-.8954-2-2-2-2 .8954-2 2"
            />
        </svg>
    );
}

function BadgeGamepad() {
    return (
        <svg viewBox="0 0 24 24" fill="none" className="about-badge about-badge--gamepad" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                d="M16 9v2m0 0v2m0-2h-2m2 0h2M4.982 20.0001c-1.7305 0-2.982-1-2.982-2.9565C2 15.0872 2.5119 7.4882 4 6c1-1 4.5-2 8-2s7 1 8 2c1.5762 1.5763 2 7.6047 2 11.0436 0 1.9565-1.2515 2.9565-2.9821 2.9565-2.1822 0-2.8121-2.61-4.8671-2.9565-1.1508-.0435-3.1508-.0435-4.3016 0-2.055.3465-2.685 2.9565-4.8671 2.9565M10 11c0 1.1046-.8954 2-2 2s-2-.8954-2-2 .8954-2 2-2 2 .8954 2 2"
            />
        </svg>
    );
}

function BadgeMonitor() {
    return (
        <svg viewBox="0 0 24 24" fill="none" className="about-badge about-badge--monitor" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                d="M2 14v2c0 1.1046.8954 2 2 2h5.7646M2 14V4c0-1.1046.8954-2 2-2h16c1.1046 0 2 .8954 2 2v10M2 14h20m0 0v2c0 1.1046-.8954 2-2 2h-5.7593m0 0h-4.476m4.476 0L16 22H8l1.7646-4"
            />
        </svg>
    );
}

function BadgeHeadset() {
    return (
        <svg viewBox="0 0 24 24" fill="none" className="about-badge about-badge--headset" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                d="M21.4247 14.5164c-.4125-.6717-1.0295-1.2049-1.7946-1.4782-.5841-.1499-1.2942.1503-1.5164.7495l-2.0855 6.4178c-.1536.6241.345 1.3517.8982 1.6041 1.8126.6474 3.7697-.4095 4.3711-2.3607l.5256-1.7053c.3476-1.1277.1664-2.3073-.3984-3.2272m0 0C22 13.0382 22 11.6429 22 11.6429 22 6 18 2 12 2S2 6 2 11.6429c0 0 0 1.3953.5753 2.8735m0 0c.4125-.6717 1.0296-1.2049 1.7946-1.4782.5841-.1499 1.2942.1503 1.5164.7495l2.0855 6.4178c.1536.6241-.345 1.3517-.8982 1.6041-1.8126.6474-3.7696-.4095-4.371-2.3607l-.5257-1.7053c-.3476-1.1277-.1664-2.3073.3984-3.2272"
            />
        </svg>
    );
}

function SocialIcon({ id }: { id: string }) {
    if (id === 'whatsapp') {
        return (
            <svg viewBox="0 0 24 24" fill="none" className="online-card-icon" aria-hidden="true">
                <path
                    stroke="currentColor"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth="1"
                    vectorEffect="non-scaling-stroke"
                    d="M12.0019 22.002c5.524 0 10.002-4.4781 10.002-10.002s-4.478-10.002-10.002-10.002C6.478 1.998 2 6.476 2 12c0 1.8889.434 3.4979 1.344 5.005l-1.3395 4.9802a.01.01 0 0 0 .0123.0122l4.9556-1.3314c1.513.9202 3.1293 1.336 5.0295 1.336"
                />
                <path
                    stroke="currentColor"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth="1.2"
                    vectorEffect="non-scaling-stroke"
                    d="M9.5164 7c.2855 0 .5571.184.6631.449l.5872 1.4677a.953.953 0 0 1 .0487.5451c-.1034.504-.6497.8722-.992 1.2146-.1174.1174-.1667.2881-.1186.4472.4595 1.5055 1.6659 2.7119 3.1714 3.1714.159.0483.3298-.0012.4471-.1186l.7327-.7326c.2636-.2635.681-.3492 1.0271-.2107l1.4679.5871c.342.1368.449.4628.449.7988C17 15.934 15.934 17 14.619 17c-4.0528 0-7.5066-3.1949-7.6164-7.2957l-.0012-.0031-.001-.0014L7 9.698C7 8.1971 7.9786 7 9.5164 7"
                />
            </svg>
        );
    }

    if (id === 'linkedin') {
        return (
            <svg viewBox="0 0 24 24" fill="none" className="online-card-icon" aria-hidden="true">
                <path
                    stroke="currentColor"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth="1"
                    vectorEffect="non-scaling-stroke"
                    d="M7 18v-8m4 8v-5m0 0c0-4 6-4 6 0v5m-6-5v-3M6.99 7H7M2 20V4c0-1.1046.8954-2 2-2h16c1.1046 0 2 .8954 2 2v16c0 1.1046-.8954 2-2 2H4c-1.1046 0-2-.8954-2-2"
                />
            </svg>
        );
    }

    return (
        <svg viewBox="0 0 24 24" fill="none" className="online-card-icon" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="1"
                vectorEffect="non-scaling-stroke"
                d="M10 22v-1.5m7 1.5v-3.2421c0-.5983-.1839-1.1183-.4804-1.588-.2034-.3223-.0641-.7795.3033-.8805C19.8661 15.4528 22 14.1077 22 9.6461c0-1.16-.3801-2.2505-1.0481-3.1997-.1663-.2362-.2494-.3543-.2694-.4613s.0148-.2466.0843-.5258c.2828-1.1364.2645-2.3431-.16-3.431 0 0-.8772-.2859-2.8738.9614-.4558.2848-.6837.4272-.8845.459-.2007.0319-.4691-.0349-1.0058-.1683C15.1087 3.098 14.3524 3 13.5 3s-1.6087.098-2.3427.2804c-.5367.1334-.8051.2002-1.0058.1683-.2008-.0318-.4287-.1742-.8845-.459-1.9966-1.2473-2.8738-.9615-2.8738-.9615-.4245 1.088-.4428 2.2947-.16 3.4311.0695.2792.1043.4188.0843.5258s-.1031.225-.2694.4613C5.3801 7.3956 5 8.4861 5 9.6461c0 4.4616 2.134 5.8067 5.1771 6.6433.3674.101.5067.5582.3033.8805-.2965.4697-.4804.9897-.4804 1.588V20.5M2 17c1.6992 3.536 4.3152 5.3424 8 3.5"
            />
        </svg>
    );
}

export default function About({ heading, bio, testimonials, expertise, life, socials }: Props) {
    return (
        <div className="about-page">
            <Head title="About – mrbortey" />
            <div className="about-intro">
                <h1 className="about-title">{heading}</h1>
                <div className="about-bio-row">
                    <div className="about-bio">
                        {bio.map((paragraph, index) => (
                            <Fragment key={index}>
                                {index > 0 && (
                                    <>
                                        <br />
                                        <br />
                                    </>
                                )}
                                {paragraph.lead && <strong>{paragraph.lead}</strong>}
                                {paragraph.text}
                            </Fragment>
                        ))}
                    </div>
                    <div className="about-badges">
                        <BadgeNetwork />
                        <BadgeGamepad />
                        <BadgeMonitor />
                        <BadgeHeadset />
                    </div>
                </div>
            </div>

            <div className="about-testimonials">
                <div className="testimonials-panel">
                    <h2 className="testimonials-title">Testimonials</h2>
                    <TestimonialSlider items={testimonials} />
                    <div className="testimonials-circle testimonials-circle--ring" aria-hidden="true" />
                    <div className="testimonials-circle testimonials-circle--dot" aria-hidden="true" />
                </div>
            </div>

            <div className="about-expertise">
                <div className="expertise-panel">
                    <h2 className="expertise-title">Expertise</h2>
                    <div className="expertise-icons">
                        {expertise.map((item) => (
                            <img
                                key={item.slug}
                                src={item.src}
                                alt={item.alt}
                                className={`expertise-icon expertise-icon--${item.slug}`}
                            />
                        ))}
                    </div>
                </div>
            </div>

            <div className="about-life">
                {life.map((card) => (
                    <div key={card.title} className="life-card">
                        <h2 className="life-title">{card.title}</h2>
                        <p className="life-body">{card.body}</p>
                    </div>
                ))}
            </div>

            <div className="about-online">
                <h2 className="online-title">Online</h2>
                <div className="online-cards">
                    {socials.map((social) => (
                        <div key={social.id} className={`online-card online-card--${social.id}`}>
                            <div className="online-card-head">
                                <SocialIcon id={social.id} />
                                <span className="online-card-label">{social.label}</span>
                            </div>
                            <a className="online-card-link" href={social.href}>
                                <span className="online-card-value">{social.value}</span>
                            </a>
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
}

About.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
