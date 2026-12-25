type Logo = { src: string };

export default function LogosSection({ content }: { content: unknown }) {
    const { logos } = content as { logos: Logo[] };

    return (
        <div className="home-logos" aria-hidden="true">
            <div className="home-logos-inner">
                <div className="logo-slider">
                    <div className="logo-track">
                        {[...logos, ...logos].map((logo, index) => (
                            <img key={`${logo.src}-${index}`} src={logo.src} alt="" />
                        ))}
                    </div>
                </div>
            </div>
        </div>
    );
}
