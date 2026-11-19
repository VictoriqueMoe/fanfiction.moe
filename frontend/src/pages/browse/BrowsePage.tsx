import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CatalogueCabinet } from "../../components/library/CatalogueCabinet/CatalogueCabinet";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { WavyUnderline } from "../../components/library/WavyUnderline/WavyUnderline";
import { counted, countedWithHidden, countFormat, hiddenByFilters } from "../../domain/works";
import { useBrowse } from "../../hooks/queries/works";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./BrowsePage.module.css";

export function BrowsePage() {
    usePageTitle("The card catalogue");
    const { browse, loading, error } = useBrowse();
    const fandoms = browse?.media_types.reduce((sum, mediaType) => sum + mediaType.category_count, 0) ?? 0;
    const stories =
        (browse?.media_types.reduce((sum, mediaType) => sum + mediaType.story_count, 0) ?? 0) +
        (browse?.no_fandom.story_count ?? 0);
    const hidden =
        (browse?.media_types.reduce((sum, mediaType) => sum + mediaType.hidden_count, 0) ?? 0) +
        (browse?.no_fandom.hidden_count ?? 0);

    return (
        <div className={styles.page}>
            <PageTitle
                title="The card catalogue"
                lede={
                    browse === null
                        ? "Pick where the story comes from, then the fandom."
                        : `Pick where the story comes from, then the fandom. ${counted(fandoms, "fandom", "fandoms")} and ${counted(stories, "story", "stories")} so far${hidden > 0 ? `, and ${hiddenByFilters(hidden)}` : ""}.`
                }
            />

            {error !== null && <Banner tone="danger">{errorMessage(error, "Browse could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading…</p>}

            {browse !== null && (
                <>
                    <section aria-labelledby="media-title" className={styles.section}>
                        <h2 id="media-title" className={styles.sectionTitle}>
                            Fanfiction, by where it comes from
                            <WavyUnderline tone={2} />
                        </h2>
                        <CatalogueCabinet
                            drawers={[
                                ...browse.media_types.map(mediaType => ({
                                    to: `/browse/${mediaType.slug}`,
                                    name: mediaType.name,
                                    count: `${counted(mediaType.category_count, "fandom", "fandoms")}, ${countedWithHidden(mediaType.story_count, mediaType.hidden_count, "story", "stories")}`,
                                })),
                                {
                                    to: `/browse/${browse.no_fandom.slug}`,
                                    name: browse.no_fandom.name,
                                    count: countedWithHidden(
                                        browse.no_fandom.story_count,
                                        browse.no_fandom.hidden_count,
                                        "story",
                                        "stories",
                                    ),
                                },
                            ]}
                        />
                    </section>

                    <section aria-labelledby="universes-title" className={styles.universes}>
                        <div className={styles.universesText}>
                            <h2 id="universes-title" className={styles.sectionTitle}>
                                Original universes
                                <WavyUnderline tone={3} />
                            </h2>
                            <p className={styles.lede}>
                                Worlds made here by writers on this site, with their own characters, lore and stories.
                                Anyone can write in an open universe.
                            </p>
                            <div className={styles.actions}>
                                <ButtonLink to="/browse/universes" variant="primary">
                                    See every universe
                                </ButtonLink>
                                <ButtonLink to="/universes/new">Start a universe</ButtonLink>
                            </div>
                        </div>
                        <TapedNote tone="mint" className={styles.tally}>
                            <p className={styles.tallyNumber}>{countFormat.format(browse.universes.category_count)}</p>
                            <p>
                                {browse.universes.category_count === 1 ? "universe" : "universes"},{" "}
                                {counted(browse.universes.story_count, "story", "stories")} so far
                                {browse.universes.hidden_count > 0 &&
                                    `, and ${hiddenByFilters(browse.universes.hidden_count)}`}
                            </p>
                        </TapedNote>
                    </section>
                </>
            )}
        </div>
    );
}
