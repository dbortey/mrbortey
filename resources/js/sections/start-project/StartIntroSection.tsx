export default function StartIntroSection({ content }: { content: unknown }) {
    const { title } = content as { title: string };

    return <h1 className="start-project-title">{title}</h1>;
}
