import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';
import SectionList from '../sections/SectionList';
import { SLOTS } from '../sections/slots';
import type { PageSection } from '../sections/types';

type Props = {
    meta: { title: string };
    sections: PageSection[];
};

function inSlot(sections: PageSection[], slot: string) {
    const types = SLOTS.home[slot];
    return sections.filter((section) => types.includes(section.type));
}

export default function Home({ meta, sections }: Props) {
    return (
        <section className="home-section">
            <Head title={meta.title} />
            <SectionList sections={inSlot(sections, 'top')} />
            <div className="home-content">
                <div className="home-hero-row">
                    <div className="home-hero">
                        <SectionList sections={inSlot(sections, 'hero')} />
                    </div>
                </div>
                <SectionList sections={inSlot(sections, 'connect')} />
            </div>
        </section>
    );
}

Home.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
