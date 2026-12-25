import type { ReactNode } from 'react';
import NavRail from '../components/NavRail';

export default function SiteLayout({ children }: { children: ReactNode }) {
    return (
        <div className="site-shell">
            <NavRail />
            <main className="site-main">{children}</main>
        </div>
    );
}
