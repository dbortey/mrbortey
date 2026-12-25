export type FieldOption = { value: string; label: string };

export type FieldItem = {
    kind?: string;
    fields?: FieldSchema[];
    alt?: boolean;
    focal?: boolean;
    dims?: boolean;
};

export type FieldSchema = {
    key: string;
    label: string;
    kind: string;
    options?: FieldOption[];
    item?: FieldItem;
    fields?: FieldSchema[];
    alt?: boolean;
    focal?: boolean;
    dims?: boolean;
    min?: number;
    max?: number;
};

export type SectionSchema = {
    type: string;
    label: string;
    slot?: string;
    variants: string[];
    fields: FieldSchema[];
};

export type SlotSchema = { key: string; label: string };

export type PageSchema = {
    label: string;
    path: string;
    file: string;
    slots?: SlotSchema[];
    sections: SectionSchema[];
};

export type TokenSchema = { name: string; label: string; kind: string; options?: string[] };
export type TokenGroup = { label: string; tokens: TokenSchema[] };

export type Schema = {
    version: number;
    tokens: { file: string; groups: TokenGroup[] };
    pages: Record<string, PageSchema>;
    works: { label: string; fields: FieldSchema[] };
};

export type SectionDoc = {
    type: string;
    variant?: string;
    visible: boolean;
    content: Record<string, unknown>;
    [key: string]: unknown;
};

export type PageDoc = {
    meta?: { title?: string };
    sections?: SectionDoc[];
    [key: string]: unknown;
};

export type ProjectDoc = {
    slug: string;
    title: string;
    [key: string]: unknown;
};

export type NavItem = { label: string; href: string };
export type SiteDoc = { nav: NavItem[]; contact: Record<string, string> };

export type EditorState = {
    schema: Schema;
    site: SiteDoc;
    pages: Record<string, PageDoc>;
    works: ProjectDoc[];
    tokens: Record<string, string>;
    media: string[];
};

export type Snapshot = { id: string; modifiedAt: string };
