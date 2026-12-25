export default function TechPills({ pills }: { pills: string[] }) {
    return (
        <div className="home-pills">
            <div className="home-pills-track">
                {pills.map((pill, index) => (
                    <div key={`${pill}-${index}`} className="pill">
                        <span>{pill}</span>
                    </div>
                ))}
            </div>
        </div>
    );
}
