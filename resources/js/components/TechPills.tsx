export default function TechPills({ pills }: { pills: string[] }) {
    return (
        <div className="flex flex-wrap gap-2">
            {pills.map((pill) => (
                <span
                    key={pill}
                    className="rounded-pill border border-accent/60 bg-primary-hover/50 px-3 py-1 text-sm text-surface/90"
                >
                    {pill}
                </span>
            ))}
        </div>
    );
}
