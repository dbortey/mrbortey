import { Fragment } from 'react';

type BioParagraph = { lead?: string; text: string };
type BioContent = { heading: string; paragraphs: BioParagraph[] };

function BadgeNetwork() {
    return (
        <svg viewBox="0 0 24 24" fill="none" className="about-badge about-badge--network" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                d="M17 20h-.2c-1.6802 0-2.5202 0-3.162-.327a3 3 0 0 1-1.311-1.311C12 17.7202 12 16.8802 12 15.2V8.8c0-1.6802 0-2.5202.327-3.162a3 3 0 0 1 1.311-1.311C14.2798 4 15.1198 4 16.8 4h.2m0 16c0 1.1046.8954 2 2 2s2-.8954 2-2-.8954-2-2-2-2 .8954-2 2m0-16c0 1.1046.8954 2 2 2s2-.8954 2-2-.8954-2-2-2-2 .8954-2 2M7 12h10M7 12c0 1.1046-.8954 2-2 2s-2-.8954-2-2 .8954-2 2-2 2 .8954 2 2m10 0c0 1.1046.8954 2 2 2s2-.8954 2-2-.8954-2-2-2-2 .8954-2 2"
            />
        </svg>
    );
}

function BadgeGamepad() {
    return (
        <svg viewBox="0 0 24 24" fill="none" className="about-badge about-badge--gamepad" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                d="M16 9v2m0 0v2m0-2h-2m2 0h2M4.982 20.0001c-1.7305 0-2.982-1-2.982-2.9565C2 15.0872 2.5119 7.4882 4 6c1-1 4.5-2 8-2s7 1 8 2c1.5762 1.5763 2 7.6047 2 11.0436 0 1.9565-1.2515 2.9565-2.9821 2.9565-2.1822 0-2.8121-2.61-4.8671-2.9565-1.1508-.0435-3.1508-.0435-4.3016 0-2.055.3465-2.685 2.9565-4.8671 2.9565M10 11c0 1.1046-.8954 2-2 2s-2-.8954-2-2 .8954-2 2-2 2 .8954 2 2"
            />
        </svg>
    );
}

function BadgeMonitor() {
    return (
        <svg viewBox="0 0 24 24" fill="none" className="about-badge about-badge--monitor" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                d="M2 14v2c0 1.1046.8954 2 2 2h5.7646M2 14V4c0-1.1046.8954-2 2-2h16c1.1046 0 2 .8954 2 2v10M2 14h20m0 0v2c0 1.1046-.8954 2-2 2h-5.7593m0 0h-4.476m4.476 0L16 22H8l1.7646-4"
            />
        </svg>
    );
}

function BadgeHeadset() {
    return (
        <svg viewBox="0 0 24 24" fill="none" className="about-badge about-badge--headset" aria-hidden="true">
            <path
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                d="M21.4247 14.5164c-.4125-.6717-1.0295-1.2049-1.7946-1.4782-.5841-.1499-1.2942.1503-1.5164.7495l-2.0855 6.4178c-.1536.6241.345 1.3517.8982 1.6041 1.8126.6474 3.7697-.4095 4.3711-2.3607l.5256-1.7053c.3476-1.1277.1664-2.3073-.3984-3.2272m0 0C22 13.0382 22 11.6429 22 11.6429 22 6 18 2 12 2S2 6 2 11.6429c0 0 0 1.3953.5753 2.8735m0 0c.4125-.6717 1.0296-1.2049 1.7946-1.4782.5841-.1499 1.2942.1503 1.5164.7495l2.0855 6.4178c.1536.6241-.345 1.3517-.8982 1.6041-1.8126.6474-3.7696-.4095-4.371-2.3607l-.5257-1.7053c-.3476-1.1277-.1664-2.3073.3984-3.2272"
            />
        </svg>
    );
}

export default function BioSection({ content }: { content: unknown }) {
    const { heading, paragraphs } = content as BioContent;

    return (
        <div className="about-intro">
            <h1 className="about-title">{heading}</h1>
            <div className="about-bio-row">
                <div className="about-bio">
                    {paragraphs.map((paragraph, index) => (
                        <Fragment key={index}>
                            {index > 0 && (
                                <>
                                    <br />
                                    <br />
                                </>
                            )}
                            {paragraph.lead && <strong>{paragraph.lead}</strong>}
                            {paragraph.text}
                        </Fragment>
                    ))}
                </div>
                <div className="about-badges">
                    <BadgeNetwork />
                    <BadgeGamepad />
                    <BadgeMonitor />
                    <BadgeHeadset />
                </div>
            </div>
        </div>
    );
}
