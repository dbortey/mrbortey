import { Fragment, useEffect, useState } from 'react';

type Testimonial = { quote: string[]; author: string; role: string };
type TestimonialsContent = { title: string; items: Testimonial[] };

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

export default function TestimonialsSection({ content }: { content: unknown }) {
    const { title, items } = content as TestimonialsContent;

    return (
        <div className="about-testimonials">
            <div className="testimonials-panel">
                <h2 className="testimonials-title">{title}</h2>
                <TestimonialSlider items={items} />
                <div className="testimonials-circle testimonials-circle--ring" aria-hidden="true" />
                <div className="testimonials-circle testimonials-circle--dot" aria-hidden="true" />
            </div>
        </div>
    );
}
