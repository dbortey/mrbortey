import type { SectionDefinition } from './types';
import ContactCardsSection from './home/ContactCardsSection';
import HeroSection from './home/HeroSection';
import LogosSection from './home/LogosSection';
import TechPillsSection from './home/TechPillsSection';
import TickersSection from './home/TickersSection';

export const registry: Record<string, SectionDefinition> = {
    logos: { component: LogosSection },
    hero: { component: HeroSection },
    tickers: { component: TickersSection },
    'tech-pills': { component: TechPillsSection },
    'contact-cards': { component: ContactCardsSection },
};
