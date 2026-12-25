import type { SectionDefinition } from './types';
import BioSection from './about/BioSection';
import ExpertiseSection from './about/ExpertiseSection';
import LifeSection from './about/LifeSection';
import SocialsSection from './about/SocialsSection';
import TestimonialsSection from './about/TestimonialsSection';
import ContactCardsSection from './home/ContactCardsSection';
import HeroSection from './home/HeroSection';
import LogosSection from './home/LogosSection';
import TechPillsSection from './home/TechPillsSection';
import TickersSection from './home/TickersSection';
import StartFormSection from './start-project/StartFormSection';
import StartIntroSection from './start-project/StartIntroSection';

export const registry: Record<string, SectionDefinition> = {
    logos: { component: LogosSection },
    hero: { component: HeroSection },
    tickers: { component: TickersSection },
    'tech-pills': { component: TechPillsSection },
    'contact-cards': { component: ContactCardsSection },
    bio: { component: BioSection },
    testimonials: { component: TestimonialsSection },
    expertise: { component: ExpertiseSection },
    life: { component: LifeSection },
    socials: { component: SocialsSection },
    'start-intro': { component: StartIntroSection },
    'start-form': { component: StartFormSection },
};
