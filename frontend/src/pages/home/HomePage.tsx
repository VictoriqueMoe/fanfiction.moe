import { useSiteInfo } from "../../hooks/useSiteInfo";

export function HomePage() {
    const siteInfo = useSiteInfo();

    return (
        <main>
            <h1 dir="auto">{siteInfo.site_name}</h1>
            {siteInfo.site_description !== "" && <p dir="auto">{siteInfo.site_description}</p>}
            <p>Version {siteInfo.version}</p>
        </main>
    );
}
