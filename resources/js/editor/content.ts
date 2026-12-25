import type { FieldItem, FieldSchema, PageDoc, SectionDoc, SectionSchema, SlotSchema } from './types';

export function slugify(value: string): string {
    return value
        .toLowerCase()
        .normalize('NFKD')
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-+|-+$/g, '');
}

export function isRecord(value: unknown): value is Record<string, unknown> {
    return typeof value === 'object' && value !== null && !Array.isArray(value);
}

export function asRecord(value: unknown): Record<string, unknown> {
    return isRecord(value) ? value : {};
}

export function setField(object: Record<string, unknown>, key: string, value: unknown): Record<string, unknown> {
    return { ...object, [key]: value };
}

export function defaultValue(field: FieldSchema): unknown {
    switch (field.kind) {
        case 'text':
        case 'textarea':
        case 'url':
        case 'select':
            return '';
        case 'number':
            return 0;
        case 'boolean':
            return false;
        case 'highlight-paragraph':
            return { text: '', emphasis: '' };
        case 'image':
            return { src: '' };
        case 'group': {
            const out: Record<string, unknown> = {};
            for (const child of field.fields ?? []) {
                out[child.key] = defaultValue(child);
            }
            return out;
        }
        case 'list':
            return [];
        default:
            return '';
    }
}

export function defaultItem(item: FieldItem): unknown {
    if (item.kind === 'string') {
        return '';
    }
    if (item.kind === 'image') {
        return { src: '' };
    }
    if (item.kind === 'highlight-paragraph') {
        return { text: '', emphasis: '' };
    }
    const out: Record<string, unknown> = {};
    for (const child of item.fields ?? []) {
        out[child.key] = defaultValue(child);
    }
    return out;
}

export function highlightError(value: unknown): string | null {
    const paragraph = asRecord(value);
    const text = typeof paragraph.text === 'string' ? paragraph.text : '';
    const emphasis = typeof paragraph.emphasis === 'string' ? paragraph.emphasis : '';
    if (emphasis && !text.includes(emphasis)) {
        return 'Highlight must be a substring of the text';
    }
    return null;
}

export function pageSections(page: PageDoc | undefined): SectionDoc[] {
    return Array.isArray(page?.sections) ? (page.sections as SectionDoc[]) : [];
}

export function pageSlots(pageSchema: PageSchemaLike): SlotSchema[] {
    if (pageSchema.slots && pageSchema.slots.length > 0) {
        return pageSchema.slots;
    }
    return [{ key: 'main', label: 'Main' }];
}

type PageSchemaLike = { slots?: SlotSchema[]; sections: SectionSchema[] };

export function slotForType(pageSchema: PageSchemaLike, type: string): string {
    const definition = pageSchema.sections.find((section) => section.type === type);
    return definition?.slot || 'main';
}

export function moveSectionWithinSlot(
    sections: SectionDoc[],
    pageSchema: PageSchemaLike,
    index: number,
    delta: number,
): SectionDoc[] {
    if (index < 0 || index >= sections.length) {
        return sections;
    }
    const slot = slotForType(pageSchema, sections[index].type);
    const indices = sections
        .map((section, i) => (slotForType(pageSchema, section.type) === slot ? i : -1))
        .filter((i) => i >= 0);
    const position = indices.indexOf(index);
    const target = position + delta;
    if (target < 0 || target >= indices.length) {
        return sections;
    }
    const swap = indices[target];
    const next = [...sections];
    const temporary = next[index];
    next[index] = next[swap];
    next[swap] = temporary;
    return next;
}
