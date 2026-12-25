import TechPills from '../../components/TechPills';

export default function TechPillsSection({ content }: { content: unknown }) {
    const { pills } = content as { pills: string[] };

    return <TechPills pills={pills} />;
}
