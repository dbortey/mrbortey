import ProfileCard, { type Profile } from '../../components/ProfileCard';
import SkillBar from '../../components/SkillBar';

type Skill = { label: string; value: number };

type HeroContent = {
    heading: string;
    lede: string;
    skills: Skill[];
    profile: Profile;
};

export default function HeroSection({ content }: { content: unknown }) {
    const { heading, lede, skills, profile } = content as HeroContent;

    return (
        <div className="home-hero-top">
            <div className="home-copy">
                <h1 className="home-heading">{heading}</h1>
                <p className="home-lede">{lede}</p>
                <div className="home-skills home-skills--desktop">
                    {skills.map((skill) => (
                        <SkillBar key={skill.label} {...skill} />
                    ))}
                </div>
            </div>

            <ProfileCard profile={profile} />

            <div className="home-skills home-skills--mobile">
                {skills.map((skill) => (
                    <SkillBar key={skill.label} {...skill} />
                ))}
            </div>
        </div>
    );
}
