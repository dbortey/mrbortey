type Social = { id: string; label: string; value: string; href: string };
type SocialsContent = { title: string; cards: Social[] };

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

export default function SocialsSection({ content }: { content: unknown }) {
    const { title, cards } = content as SocialsContent;

    return (
        <div className="about-online">
            <h2 className="online-title">{title}</h2>
            <div className="online-cards">
                {cards.map((social) => (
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
    );
}
