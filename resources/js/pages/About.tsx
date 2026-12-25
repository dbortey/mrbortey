import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';
import SectionList from '../sections/SectionList';
import type { PageSection } from '../sections/types';

type Props = {
    meta: { title: string };
    sections: PageSection[];
};

export default function About({ meta, sections }: Props) {
    return (
        <div className="about-page">
            <Head title={meta.title} />
            <SectionList sections={sections} />
        </div>
    );
}

About.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
