import { Link, useForm, usePage } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import type { Site } from '../../types';

type ContactCardsContent = {
    mailTitle: string;
    mailSuccess: string;
    whatsappTitle: string;
    worksTitle: string;
    worksCta: string;
};

function WhatsAppIcon() {
    return (
        <svg
            xmlns="http://www.w3.org/2000/svg"
            width="24"
            height="24"
            fill="none"
            viewBox="0 0 24 24"
            className="whatsapp-icon"
            aria-hidden="true"
        >
            <path
                stroke="#3b0764"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                d="M12.0019 22.002c5.524 0 10.002-4.4781 10.002-10.002s-4.478-10.002-10.002-10.002C6.478 1.998 2 6.476 2 12c0 1.8889.434 3.4979 1.344 5.005l-1.3395 4.9802a.01.01 0 0 0 .0123.0122l4.9556-1.3314c1.513.9202 3.1293 1.336 5.0295 1.336"
                vectorEffect="non-scaling-stroke"
            />
            <path
                stroke="#3b0764"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                d="M9.5164 7c.2855 0 .5571.184.6631.449l.5872 1.4677a.953.953 0 0 1 .0487.5451c-.1034.504-.6497.8722-.992 1.2146-.1174.1174-.1667.2881-.1186.4472.4595 1.5055 1.6659 2.7119 3.1714 3.1714.159.0483.3298-.0012.4471-.1186l.7327-.7326c.2636-.2635.681-.3492 1.0271-.2107l1.4679.5871c.342.1368.449.4628.449.7988C17 15.934 15.934 17 14.619 17c-4.0528 0-7.5066-3.1949-7.6164-7.2957l-.0012-.0031-.001-.0014L7 9.698C7 8.1971 7.9786 7 9.5164 7"
                vectorEffect="non-scaling-stroke"
            />
        </svg>
    );
}

function CheckIcon() {
    return (
        <svg
            xmlns="http://www.w3.org/2000/svg"
            width="24"
            height="24"
            fill="none"
            viewBox="0 0 24 24"
            className="mail-success-icon"
            aria-hidden="true"
        >
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                d="m18.9366 8.1269 2.3413-2.3414c.3988-.3988.3988-1.0453 0-1.4441L19.6586 2.722c-.3988-.3988-1.0453-.3988-1.4441 0l-2.3414 2.3413m3.0635 3.0635-13.574 13.574c-.3988.3988-1.0454.3988-1.4442 0l-1.6193-1.6193c-.3988-.3988-.3988-1.0453 0-1.4441l13.574-13.574m3.0635 3.0634-3.0635-3.0634M7.7039 2v2.0423m0 0v2.0423m0-2.0423H5.6616m2.0423 0h2.0423m10.2115 9.1903v2.0423m0 0v2.0423m0-2.0423h-2.0423m2.0423 0H22"
                vectorEffect="non-scaling-stroke"
            />
        </svg>
    );
}

export default function ContactCardsSection({ content }: { content: unknown }) {
    const { mailTitle, mailSuccess, whatsappTitle, worksTitle, worksCta } = content as ContactCardsContent;
    const { contact } = usePage<{ site: Site }>().props.site;
    const [sent, setSent] = useState(false);
    const form = useForm({ name: '', email: '', website: '' });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/mail-me', {
            preserveScroll: true,
            onSuccess: () => {
                setSent(true);
                form.reset();
            },
        });
    }

    return (
        <div className="home-connect">
            <div className="home-card mail-card">
                <h2 className="home-card-title">{mailTitle}</h2>
                {sent ? (
                    <div className="mail-success" role="status" aria-live="polite">
                        <p className="mail-success-text">{mailSuccess}</p>
                        <CheckIcon />
                    </div>
                ) : (
                    <form className="mail-form" onSubmit={submit} noValidate>
                        <div className="hp-field" aria-hidden="true">
                            <label htmlFor="home-website">Leave this field empty</label>
                            <input
                                id="home-website"
                                name="website"
                                type="text"
                                tabIndex={-1}
                                autoComplete="off"
                                value={form.data.website}
                                onChange={(event) => form.setData('website', event.target.value)}
                            />
                        </div>

                        <div className="form-field">
                            <label className="sr-only" htmlFor="home-name">
                                Your Name
                            </label>
                            <input
                                id="home-name"
                                className="live-input"
                                name="name"
                                type="text"
                                placeholder="Your Name here"
                                autoComplete="name"
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                            />
                        </div>

                        <div className="form-field">
                            <label className="sr-only" htmlFor="home-email">
                                Your Email
                            </label>
                            <input
                                id="home-email"
                                className="live-input"
                                name="email"
                                type="email"
                                placeholder="Your Email here"
                                autoComplete="email"
                                value={form.data.email}
                                onChange={(event) => form.setData('email', event.target.value)}
                            />
                        </div>

                        {(form.errors.name || form.errors.email) && (
                            <p className="form-error" role="alert">
                                {form.errors.name ?? form.errors.email}
                            </p>
                        )}

                        <div className="mail-submit-row">
                            <button className="live-submit mail-submit" type="submit" disabled={form.processing}>
                                <span>{form.processing ? 'Sending...' : 'Submit'}</span>
                            </button>
                        </div>
                    </form>
                )}
            </div>

            <div className="home-card-column">
                <div className="home-card-row">
                    <div className="home-card whatsapp-card">
                        <h2 className="home-card-title">{whatsappTitle}</h2>
                        <a className="whatsapp-link" href={`tel:${contact.whatsappTel}`}>
                            <span className="whatsapp-number">
                                +233
                                <br />
                                {contact.whatsapp}
                            </span>
                        </a>
                        <WhatsAppIcon />
                    </div>

                    <div className="home-card works-card">
                        <h2 className="home-card-title">{worksTitle}</h2>
                        <Link href="/works" className="live-button">
                            {worksCta}
                        </Link>
                    </div>
                </div>
            </div>
        </div>
    );
}
