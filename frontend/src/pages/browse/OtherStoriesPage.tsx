import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryWorks } from "../../components/CategoryWorks/CategoryWorks";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { useBrowse } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import styles from "./OtherStoriesPage.module.css";

export function OtherStoriesPage() {
    const { browse } = useBrowse();
    const { user } = useAuth();
    const name = browse?.no_fandom.name ?? "No fandom";
    usePageTitle(name);

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: "/browse", label: "Card catalogue" }]}
                title={name}
                lede="Original fiction, poetry and other writing not set in any fandom or universe. Choose No fandom when you post a story to list it here."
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
