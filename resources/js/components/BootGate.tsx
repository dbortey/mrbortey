import { useEffect, type ReactNode } from 'react';
import { preloadSite, type PreloadData } from '../preload';

export default function BootGate({ preload, children }: { preload?: PreloadData; children: ReactNode }) {
    useEffect(() => {
        void preloadSite(preload);
    }, [preload]);

    return <>{children}</>;
}
