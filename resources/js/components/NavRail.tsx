import { Link, usePage } from '@inertiajs/react';
import type { Site } from '../types';

export default function NavRail() {
    const { url, props } = usePage<{ site: Site }>();
    const items = props.site.nav;

    return (
        <header className="site-header">
            <nav className="site-nav" aria-label="Main navigation">
                <div className="site-nav-links">
                    {items.map((item) => {
                        const base = item.href.split('#')[0];
                        const active = base === '/' ? url === '/' : url === base || url.startsWith(`${base}?`);

                        return (
                            <Link
                                key={item.label}
                                href={item.href}
                                prefetch="mount"
                                aria-current={active ? 'page' : undefined}
                                className={`nav-link${active ? ' nav-link--current' : ''}`}
                            >
                                <span className="nav-label">{item.label}</span>
                            </Link>
                        );
                    })}
                </div>
            </nav>
        </header>
    );
}
