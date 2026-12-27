import { useEffect, useRef, useState } from 'react';

const animatedSkills = new Set<string>();

export default function SkillBar({ label, value }: { label: string; value: number }) {
    const ref = useRef<HTMLDivElement>(null);
    const [visible, setVisible] = useState(() => animatedSkills.has(label));

    useEffect(() => {
        if (animatedSkills.has(label)) {
            return;
        }

        const element = ref.current;
        if (!element || typeof IntersectionObserver === 'undefined') {
            animatedSkills.add(label);
            setVisible(true);
            return;
        }

        const observer = new IntersectionObserver(
            (entries) => {
                if (entries.some((entry) => entry.isIntersecting)) {
                    animatedSkills.add(label);
                    setVisible(true);
                    observer.disconnect();
                }
            },
            { threshold: 0.4 },
        );
        observer.observe(element);
        return () => observer.disconnect();
    }, [label]);

    return (
        <div ref={ref} className="skill-row">
            <div className="skill-label">{label}</div>
            <div className="skill-meter">
                <div className="skill-track">
                    <div className="skill-fill" style={{ width: `${visible ? value : 0}%` }} />
                </div>
                <div className="skill-value">{value}%</div>
            </div>
        </div>
    );
}
