import { Link } from "react-router";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { WorkBlurb } from "../../components/WorkBlurb/WorkBlurb";
import { useSampleMediaTypes, useSampleRecentWorks } from "../../hooks/useSampleArchive";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import styles from "./HomePage.module.css";

export function HomePage() {
    const siteInfo = useSiteInfo();
    const works = useSampleRecentWorks();
    const mediaTypes = useSampleMediaTypes();

    return (
        <div className={styles.page}>
            <section className={styles.intro} aria-labelledby="home-title">
                <h1 id="home-title" className={styles.title} dir="auto">
                    {siteInfo.site_description === ""
                        ? "A fanfiction archive that keeps your stories yours."
                        : siteInfo.site_description}
                </h1>
                <p className={styles.lede}>
                    Read and post fanfiction without your words being scraped, sold or used to train AI. Find stories by
                    fandom and character, build your own universes, and lock any story to members only.
                </p>
                <div className={styles.actions}>
                    <ButtonLink to="/browse" variant="primary" size="large">
                        Browse fandoms
                    </ButtonLink>
                    <ButtonLink to="/stories/new" size="large">
                        Post a story
                    </ButtonLink>
                </div>
                <nav aria-label="Media types" className={styles.media}>
                    {mediaTypes.map(mediaType => (
                        <Link key={mediaType.slug} to={`/browse/${mediaType.slug}`}>
                            {mediaType.name}
                        </Link>
                    ))}
                </nav>
            </section>
            <section aria-labelledby="recent-title" className={styles.recent}>
                <h2 id="recent-title">Recently updated</h2>
                <ol className={styles.list}>
                    {works.map(work => (
                        <li key={work.id}>
                            <WorkBlurb work={work} />
                        </li>
                    ))}
                </ol>
            </section>
        </div>
    );
}
