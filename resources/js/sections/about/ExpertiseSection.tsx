type ExpertiseIcon = { slug: string; icon: { src: string; alt: string; focalX?: number; focalY?: number } };
type ExpertiseContent = { title: string; icons: ExpertiseIcon[] };

export default function ExpertiseSection({ content }: { content: unknown }) {
    const { title, icons } = content as ExpertiseContent;

    return (
        <div className="about-expertise">
            <div className="expertise-panel">
                <h2 className="expertise-title">{title}</h2>
                <div className="expertise-icons">
                    {icons.map((item) => (
                        <img
                            key={item.slug}
                            src={item.icon.src}
                            alt={item.icon.alt}
                            className={`expertise-icon expertise-icon--${item.slug}`}
                        />
                    ))}
                </div>
            </div>
        </div>
    );
}
