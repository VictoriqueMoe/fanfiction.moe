import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryWorks } from "../../components/CategoryWorks/CategoryWorks";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { useBrowse } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import styles from "./OtherStoriesPage.module.css";

const OTHER_SLUG = "other";

export function OtherStoriesPage() {
    const { browse } = useBrowse();
    const { user } = useAuth();
    const name = browse?.media_types.find(mediaType => mediaType.slug === OTHER_SLUG)?.name ?? "Other";
    usePageTitle(name);

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: "/browse", label: "Card catalogue" }]}
                title={name}
                lede="Stories of their own, not set in a fandom or a universe."
                actions={
                    user !== null ? (
                        <ButtonLink to="/stories/new" variant="primary">
                            Post a story
                        </ButtonLink>
                    ) : undefined
                }
            />
            <CategoryWorks categoryId={null} characters={[]} />
        </div>
    );
}
