import { Head, Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import ProfileCard from '../components/ProfileCard';
import SkillBar from '../components/SkillBar';
import TechPills from '../components/TechPills';
import SiteLayout from '../layouts/SiteLayout';

type Skill = { label: string; value: number };
type Logo = { src: string };

type Props = {
    skills: Skill[];
    pills: string[];
    logos: Logo[];
    whatsapp: string;
    whatsappTel: string;
};

const tickerServices = ['Website design/build', 'Graphics Design', 'Mobile app', 'E-commerce website', 'Video Editing'];
const tickerWords = [
    'Figma',
    'WordPress',
    'Illustrator',
    'After Effects',
    'Antigravity',
    'Claude',
    'Shopify',
    'Supabase',
];

function TickerBand({ kind }: { kind: 'services' | 'words' }) {
    const [items, setItems] = useState<{ id: number; label: string }[]>([]);
    const nextId = useRef(0);
    const timeouts = useRef<number[]>([]);

    useEffect(() => {
        const pool = kind === 'services' ? tickerServices : tickerWords;
        const delay = kind === 'services' ? 3000 : 2000;

        const timer = window.setInterval(() => {
            const label = pool[Math.floor(Math.random() * pool.length)];
            nextId.current += 1;
            const id = nextId.current;
            setItems((current) => [...current, { id, label }]);

            let timeout = 0;
            timeout = window.setTimeout(() => {
                timeouts.current = timeouts.current.filter((entry) => entry !== timeout);
                setItems((current) => current.filter((item) => item.id !== id));
            }, 8500);
            timeouts.current.push(timeout);
        }, delay);

        return () => {
            window.clearInterval(timer);
            timeouts.current.forEach((timeout) => window.clearTimeout(timeout));
            timeouts.current = [];
        };
    }, [kind]);

    function removeItem(id: number) {
        setItems((current) => current.filter((item) => item.id !== id));
    }

    return (
        <div className={kind === 'services' ? 'services-container' : 'ticker-container'}>
            {items.map((item) => (
                <span
                    key={item.id}
                    className={kind === 'services' ? 'service-item' : 'ticker-item'}
                    onAnimationEnd={() => removeItem(item.id)}
                >
                    {item.label}
                </span>
            ))}
        </div>
    );
}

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

export default function Home({ skills, pills, logos, whatsapp, whatsappTel }: Props) {
    const [sent, setSent] = useState(false);
    const [showTickers, setShowTickers] = useState(false);
    const form = useForm({ name: '', email: '', website: '' });

    useEffect(() => {
        const media = window.matchMedia('(max-width: 767px)');
        const sync = () => setShowTickers(media.matches);

        sync();
        media.addEventListener('change', sync);
        return () => media.removeEventListener('change', sync);
    }, []);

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
        <>
            <Head title="mrbortey" />
            <section className="home-section">
                <div className="home-logos" aria-hidden="true">
                    <div className="home-logos-inner">
                        <div className="logo-slider">
                            <div className="logo-track">
                                {[...logos, ...logos].map((logo, index) => (
                                    <img key={`${logo.src}-${index}`} src={logo.src} alt="" />
                                ))}
                            </div>
                        </div>
                    </div>
                </div>

                <div className="home-content">
                    <div className="home-hero-row">
                        <div className="home-hero">
                            <div className="home-hero-top">
                                <div className="home-copy">
                                    <h1 className="home-heading">David bortey. creates designs</h1>
                                    <p className="home-lede">
                                        I design and build beautifully simple things, and I love what I do.
                                    </p>
                                    <div className="home-skills home-skills--desktop">
                                        {skills.map((skill) => (
                                            <SkillBar key={skill.label} {...skill} />
                                        ))}
                                    </div>
                                </div>

                                <ProfileCard />

                                <div className="home-skills home-skills--mobile">
                                    {skills.map((skill) => (
                                        <SkillBar key={skill.label} {...skill} />
                                    ))}
                                </div>
                            </div>

                            <div className="home-tickers" aria-hidden="true">
                                {showTickers && (
                                    <>
                                        <div className="ticker-band">
                                            <TickerBand kind="services" />
                                        </div>
                                        <div className="ticker-band">
                                            <TickerBand kind="words" />
                                        </div>
                                    </>
                                )}
                            </div>

                            <TechPills pills={pills} />
                        </div>
                    </div>

                    <div className="home-connect">
                        <div className="home-card mail-card">
                            <h2 className="home-card-title">Mail Me</h2>
                            {sent ? (
                                <div className="mail-success" role="status" aria-live="polite">
                                    <p className="mail-success-text">Thank you! Your submission has been received.</p>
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
                                        <button
                                            className="live-submit mail-submit"
                                            type="submit"
                                            disabled={form.processing}
                                        >
                                            <span>{form.processing ? 'Sending...' : 'Submit'}</span>
                                        </button>
                                    </div>
                                </form>
                            )}
                        </div>

                        <div className="home-card-column">
                            <div className="home-card-row">
                                <div className="home-card whatsapp-card">
                                    <h2 className="home-card-title">WhatsApp Me</h2>
                                    <a className="whatsapp-link" href={`tel:${whatsappTel}`}>
                                        <span className="whatsapp-number">
                                            +233
                                            <br />
                                            {whatsapp}
                                        </span>
                                    </a>
                                    <WhatsAppIcon />
                                </div>

                                <div className="home-card works-card">
                                    <h2 className="home-card-title">See My Designs</h2>
                                    <Link href="/works" className="live-button">
                                        My Works
                                    </Link>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </section>
        </>
    );
}

Home.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
