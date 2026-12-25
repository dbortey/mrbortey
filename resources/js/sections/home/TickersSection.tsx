import { useEffect, useRef, useState } from 'react';

type TickersContent = { services: string[]; words: string[] };

function TickerBand({ kind, pool }: { kind: 'services' | 'words'; pool: string[] }) {
    const [items, setItems] = useState<{ id: number; label: string }[]>([]);
    const nextId = useRef(0);
    const timeouts = useRef<number[]>([]);

    useEffect(() => {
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
    }, [kind, pool]);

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

export default function TickersSection({ content }: { content: unknown }) {
    const { services, words } = content as TickersContent;
    const [showTickers, setShowTickers] = useState(false);

    useEffect(() => {
        const media = window.matchMedia('(max-width: 767px)');
        const sync = () => setShowTickers(media.matches);

        sync();
        media.addEventListener('change', sync);
        return () => media.removeEventListener('change', sync);
    }, []);

    return (
        <div className="home-tickers" aria-hidden="true">
            {showTickers && (
                <>
                    <div className="ticker-band">
                        <TickerBand kind="services" pool={services} />
                    </div>
                    <div className="ticker-band">
                        <TickerBand kind="words" pool={words} />
                    </div>
                </>
            )}
        </div>
    );
}
