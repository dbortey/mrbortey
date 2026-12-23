export default function SkillBar({ label, value }: { label: string; value: number }) {
    return (
        <div className="grid grid-cols-[110px_1fr_44px] items-center gap-3 text-surface mobile:grid-cols-[90px_1fr_40px] mobile:gap-2">
            <span className="text-sm italic">{label}</span>
            <div className="h-3 rounded-full border border-accent bg-primary-dark">
                <div className="h-full rounded-full bg-accent" style={{ width: `${value}%` }} />
            </div>
            <span className="text-sm">{value}%</span>
        </div>
    );
}
