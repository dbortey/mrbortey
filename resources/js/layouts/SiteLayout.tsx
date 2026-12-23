import type { ReactNode } from 'react';
import NavRail from '../components/NavRail';

export default function SiteLayout({ children }: { children: ReactNode }) {
    return (
        <div className="flex min-h-screen bg-primary text-surface">
            <NavRail />
            <main className="min-w-0 flex-1 p-4 desktop:p-8">{children}</main>
        </div>
    );
}
