import { Link } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { storyHref } from "../../domain/works";
import { useInspiredWorks } from "../../hooks/queries/works";
import { usePagedList } from "../../hooks/usePagedList";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./LibraryStory.module.css";

export type InspiredStoriesProps = {
    workId: string;
};

export function InspiredStories({ workId }: InspiredStoriesProps) {
    const table = usePagedList("inspired-");
    const { list, error } = useInspiredWorks(workId, table.query);

    if (error !== null) {
        return (
            <Banner tone="danger">
                {errorMessage(error, "The stories inspired by this one could not be loaded.")}
            </Banner>
        );
    }

    if (list === null || list.total + list.hidden_count === 0) {
        return null;
    }

    return (
        <section aria-labelledby="inspired-stories-title" className={styles.inspired}>
            <h2 id="inspired-stories-title" className={styles.heading}>
                Stories inspired by this one
            </h2>
            <PaginatedTable
                label="Stories inspired by this one"
                table={table}
                total={list.total}
                hidden={list.hidden_count}
            >
                <ul className={styles.seriesList}>
                    {list.stories.map(story => (
                        <li key={story.id}>
                            <Link to={storyHref(story.id)} dir="auto">
                                {story.title}
                            </Link>{" "}
                            by <AuthorLink author={story.author} />
                        </li>
                    ))}
                </ul>
            </PaginatedTable>
        </section>
    );
}
