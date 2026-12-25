import { useRef, type PointerEvent } from 'react';

export default function ProfileCard() {
    const imageRef = useRef<HTMLImageElement>(null);

    function handlePointerMove(event: PointerEvent<HTMLDivElement>) {
        const image = imageRef.current;
        if (!image || event.pointerType === 'touch') {
            return;
        }

        const rect = event.currentTarget.getBoundingClientRect();
        const x = (event.clientX - rect.left) / rect.width - 0.5;
        const y = (event.clientY - rect.top) / rect.height - 0.5;
        image.style.transform = `rotateX(${(-y * 10).toFixed(2)}deg) rotateY(${(x * 10).toFixed(2)}deg)`;
    }

    function handlePointerLeave() {
        if (imageRef.current) {
            imageRef.current.style.transform = '';
        }
    }

    return (
        <div className="profile-card" onPointerMove={handlePointerMove} onPointerLeave={handlePointerLeave}>
            <span className="profile-ghost profile-ghost--david" aria-hidden="true">
                David
            </span>
            <span className="profile-ghost profile-ghost--bortey" aria-hidden="true">
                bortey
            </span>

            <div className="profile-card-media">
                <div className="profile-photo-frame">
                    <div className="tilt-container">
                        <img ref={imageRef} src="/images/profile-shot.webp" alt="David Bortey" className="tilt-image" />
                    </div>
                </div>
                <div className="profile-name-overlay">David</div>
            </div>

            <div className="profile-details">
                <div className="profile-role">Design Engineer</div>
                <div className="profile-badge">
                    <span>AI-Powered</span>
                </div>
            </div>
        </div>
    );
}
