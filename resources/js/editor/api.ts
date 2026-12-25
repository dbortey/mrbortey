import type { EditorState, PageDoc, ProjectDoc, SiteDoc, Snapshot } from './types';

export type EditorApi = {
    state(): Promise<EditorState>;
    saveSite(doc: SiteDoc): Promise<void>;
    savePage(name: string, doc: PageDoc): Promise<void>;
    saveWorks(projects: ProjectDoc[]): Promise<void>;
    saveTokens(values: Record<string, string>): Promise<void>;
    uploadMedia(file: File, width: number, height: number): Promise<{ src: string; width: number; height: number }>;
    history(target: string): Promise<Snapshot[]>;
    restore(target: string, snapshot: string): Promise<void>;
};

function xsrfToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

function errorMessage(data: unknown, status: number): string {
    if (data && typeof data === 'object' && 'message' in data) {
        return String((data as { message: unknown }).message);
    }
    return `Request failed with status ${status}`;
}

async function request<T>(method: string, url: string, body?: unknown): Promise<T> {
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (body !== undefined) {
        headers['Content-Type'] = 'application/json';
    }
    const token = xsrfToken();
    if (token) {
        headers['X-XSRF-TOKEN'] = token;
    }
    const response = await fetch(url, {
        method,
        headers,
        credentials: 'same-origin',
        body: body === undefined ? undefined : JSON.stringify(body),
    });
    const text = await response.text();
    const data = text ? (JSON.parse(text) as unknown) : null;
    if (!response.ok) {
        throw new Error(errorMessage(data, response.status));
    }
    return data as T;
}

export const api: EditorApi = {
    state: () => request<EditorState>('GET', '/editor/api/state'),
    saveSite: async (doc) => {
        await request<unknown>('PUT', '/editor/api/site', doc);
    },
    savePage: async (name, doc) => {
        await request<unknown>('PUT', `/editor/api/pages/${encodeURIComponent(name)}`, doc);
    },
    saveWorks: async (projects) => {
        await request<unknown>('PUT', '/editor/api/works', projects);
    },
    saveTokens: async (values) => {
        await request<unknown>('PUT', '/editor/api/tokens', { values });
    },
    uploadMedia: async (file, width, height) => {
        const form = new FormData();
        form.append('file', file);
        form.append('width', String(width));
        form.append('height', String(height));
        const headers: Record<string, string> = { Accept: 'application/json' };
        const token = xsrfToken();
        if (token) {
            headers['X-XSRF-TOKEN'] = token;
        }
        const response = await fetch('/editor/api/media', {
            method: 'POST',
            headers,
            credentials: 'same-origin',
            body: form,
        });
        const text = await response.text();
        const data = text ? (JSON.parse(text) as unknown) : null;
        if (!response.ok) {
            throw new Error(errorMessage(data, response.status));
        }
        return data as { src: string; width: number; height: number };
    },
    history: async (target) => {
        const data = await request<{ snapshots: Snapshot[] }>(
            'GET',
            `/editor/api/history/${encodeURIComponent(target)}`,
        );
        return data.snapshots ?? [];
    },
    restore: async (target, snapshot) => {
        await request<unknown>('POST', `/editor/api/history/${encodeURIComponent(target)}/restore`, { snapshot });
    },
};
