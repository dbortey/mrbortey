import type { ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';
import SectionList from '../sections/SectionList';
import type { PageSection } from '../sections/types';

type Props = {
    meta: { title: string };
    sections: PageSection[];
};

export default function StartProject({ sections }: Props) {
    return (
        <section className="start-project">
            <SectionList sections={sections} />
        </section>
    );
}

StartProject.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
