import { Link, usePage } from '@inertiajs/react';

const items = [
    { label: 'Home', href: '/' },
    { label: 'Works', href: '/works' },
    { label: 'About Me', href: '/about' },
    { label: 'Expertise', href: '/about#expertise' },
    { label: 'Start A-Project', href: '/contact' },
];

export default function NavRail() {
    const { url } = usePage();

    return (
        <nav className="flex flex-col gap-4 p-6 mobile:w-14 mobile:shrink-0 mobile:gap-2 mobile:p-1">
            {items.map((item) => {
                const active = url === item.href || (item.href !== '/' && url.startsWith(item.href.split('#')[0]));
                return (
                    <Link
                        key={item.label}
                        href={item.href}
                        className={`rounded-pill border-2 border-primary/60 px-4 py-3 mobile:border-accent/40 mobile:bg-primary-hover/30 text-center font-display text-sm transition-colors mobile:px-1 mobile:[writing-mode:vertical-rl] ${
                            active ? 'bg-surface text-primary' : 'bg-primary text-surface hover:bg-primary-hover'
                        }`}
                    >
                        {item.label}
                    </Link>
                );
            })}
        </nav>
    );
}
