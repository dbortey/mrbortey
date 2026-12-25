import type { ComponentType } from 'react';

export type PageSection = {
    type: string;
    variant?: string;
    visible: boolean;
    content: unknown;
};

export type SectionDefinition = {
    component: ComponentType<{ content: unknown }>;
    variants?: Record<string, ComponentType<{ content: unknown }>>;
};
