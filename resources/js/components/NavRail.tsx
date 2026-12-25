import { Link, usePage } from '@inertiajs/react';

const items = [
    { label: 'Home', href: '/' },
    { label: 'Works', href: '/works' },
    { label: 'About Me', href: '/about' },
    { label: 'Start A-Project', href: '/start-project' },
];

export default function NavRail() {
    const { url } = usePage();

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
