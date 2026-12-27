import { useState } from 'react';

type Logo = { src: string };

const marqueeSeconds = 30;
let marqueeStartedAt: number | null = null;

export default function LogosSection({ content }: { content: unknown }) {
    const { logos } = content as { logos: Logo[] };
    const [marqueeDelay] = useState(() => {
        const now = typeof performance === 'undefined' ? 0 : performance.now();
        if (marqueeStartedAt === null) {
            marqueeStartedAt = now;
            return 0;
        }
        return -((now - marqueeStartedAt) / 1000) % marqueeSeconds;
    });

    return (
        <div className="home-logos" aria-hidden="true">
            <div className="home-logos-inner">
                <div className="logo-slider">
                    <div className="logo-track" style={{ animationDelay: `${marqueeDelay}s` }}>
                        {[...logos, ...logos].map((logo, index) => (
                            <img key={`${logo.src}-${index}`} src={logo.src} alt="" />
                        ))}
                    </div>
                </div>
            </div>
        </div>
    );
}
