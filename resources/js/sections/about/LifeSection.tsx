type LifeCard = { title: string; body: string };

export default function LifeSection({ content }: { content: unknown }) {
    const { cards } = content as { cards: LifeCard[] };

    return (
        <div className="about-life">
            {cards.map((card) => (
                <div key={card.title} className="life-card">
                    <h2 className="life-title">{card.title}</h2>
                    <p className="life-body">{card.body}</p>
                </div>
            ))}
        </div>
    );
}
