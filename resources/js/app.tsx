import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { createRoot } from 'react-dom/client';
import BootGate from './components/BootGate';
import type { PreloadData } from './preload';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    setup({ el, App, props }) {
        if (!el) {
            throw new Error('Inertia root element was not found.');
        }
        const preload = (props.initialPage.props as { preload?: PreloadData }).preload;
        createRoot(el).render(
            <BootGate preload={preload}>
                <App {...props} />
            </BootGate>,
        );
    },
});
