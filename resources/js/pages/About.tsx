import type { ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';
import SectionList from '../sections/SectionList';
import type { PageSection } from '../sections/types';

type Props = {
    meta: { title: string };
    sections: PageSection[];
};

export default function About({ sections }: Props) {
    return (
        <div className="about-page">
            <SectionList sections={sections} />
        </div>
    );
}

About.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
