import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';
import SectionList from '../sections/SectionList';
import type { PageSection } from '../sections/types';

type Props = {
    meta: { title: string };
    sections: PageSection[];
};

export default function StartProject({ meta, sections }: Props) {
    return (
        <section className="start-project">
            <Head title={meta.title} />
            <SectionList sections={sections} />
        </section>
    );
}

StartProject.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
