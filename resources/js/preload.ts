import { router } from '@inertiajs/react';

export type PreloadData = {
    pages: string[];
    images: string[];
};

const pageModules = import.meta.glob([
    './pages/Home.tsx',
    './pages/About.tsx',
    './pages/StartProject.tsx',
    './pages/Works/Index.tsx',
    './pages/Works/Show.tsx',
    './pages/Error.tsx',
]);

let started = false;
const bootStartedAt = typeof performance !== 'undefined' ? performance.now() : Date.now();

function updateProgress(done: number, total: number) {
    const loader = document.getElementById('site-boot-loader');
    if (!loader) return;

    const percent = total > 0 ? Math.min(100, Math.round((done / total) * 100)) : 100;
    const fill = loader.querySelector<HTMLElement>('.site-boot-loader__fill');
    if (fill) fill.style.width = `${percent}%`;
    const label = loader.querySelector<HTMLElement>('.site-boot-loader__percent');
    if (label) label.textContent = `${percent}%`;
    loader.setAttribute('aria-valuenow', String(percent));
}

function delay(ms: number) {
    return new Promise<void>((resolve) => window.setTimeout(resolve, ms));
}

function withTimeout<T>(promise: Promise<T>, ms: number) {
    return Promise.race([promise, delay(ms).then(() => undefined)]);
}

function prefetchPage(href: string) {
    const target = new URL(href, window.location.origin);
    if (target.pathname === window.location.pathname) {
        return Promise.resolve();
    }

    return new Promise<void>((resolve) => {
        let finished = false;
        const finish = () => {
            if (finished) return;
            finished = true;
            window.clearTimeout(timer);
            resolve();
        };
        const timer = window.setTimeout(finish, 8000);

        try {
            router.prefetch(href, { onPrefetched: finish }, { cacheFor: '10m' });
        } catch {
            finish();
        }
    });
}

function preloadImage(src: string) {
    return new Promise<void>((resolve) => {
        let finished = false;
        const finish = () => {
            if (finished) return;
            finished = true;
            window.clearTimeout(timer);
            resolve();
        };
        const timer = window.setTimeout(finish, 8000);
        const image = new Image();
        image.decoding = 'async';
        image.onload = finish;
        image.onerror = finish;
        image.src = src;
    });
}

export async function preloadSite(preload?: PreloadData) {
    if (started || typeof window === 'undefined') return;
    started = true;

    const pages = Array.from(new Set(preload?.pages ?? []));
    const images = Array.from(new Set(preload?.images ?? []));
    const tasks: Array<() => Promise<unknown>> = [
        ...Object.values(pageModules).map((load) => () => load()),
        ...pages.map((href) => () => prefetchPage(href)),
        ...images.map((src) => () => preloadImage(src)),
    ];
    const total = tasks.length + 1;
    let done = 0;
    updateProgress(0, total);

    const runTask = async (task: () => Promise<unknown>) => {
        try {
            await task();
        } catch {
            // A failed preload must never keep the visitor stuck behind the loader.
        } finally {
            done++;
            updateProgress(done, total);
        }
    };

    const fonts = (async () => {
        try {
            if (document.fonts?.ready) {
                await withTimeout(document.fonts.ready, 8000);
            }
        } catch {
            // Font readiness is best effort.
        } finally {
            done++;
            updateProgress(done, total);
        }
    })();

    try {
        await Promise.race([Promise.all([...tasks.map(runTask), fonts]), delay(12000)]);
        updateProgress(total, total);

        const elapsed = performance.now() - bootStartedAt;
        if (elapsed < 450) {
            await delay(450 - elapsed);
        }
    } finally {
        document.documentElement.classList.add('site-ready');
        const loader = document.getElementById('site-boot-loader');
        if (loader) {
            loader.setAttribute('aria-hidden', 'true');
            window.setTimeout(() => loader.remove(), 450);
        }
    }
}
