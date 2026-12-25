import { registry } from './registry';
import type { PageSection } from './types';

export default function SectionList({ sections }: { sections: PageSection[] }) {
    return (
        <>
            {sections
                .filter((section) => section.visible)
                .map((section, index) => {
                    const definition = registry[section.type];
                    if (!definition) {
                        return null;
                    }
                    const Component =
                        (section.variant && definition.variants?.[section.variant]) || definition.component;
                    return <Component key={`${section.type}-${index}`} content={section.content} />;
                })}
        </>
    );
}
