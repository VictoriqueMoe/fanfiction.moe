import { useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { UniverseShelf } from "../../components/library/UniverseShelf/UniverseShelf";
import { Pagination } from "../../components/Pagination/Pagination";
import { pageFrom } from "../../domain/filters";
import { counted } from "../../domain/works";
import { UNIVERSES_PAGE_SIZE, useUniverses } from "../../hooks/queries/universes";
import { useAuth } from "../../hooks/useAuth";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./UniversesPage.module.css";

export function UniversesPage() {
    const [params] = useSearchParams();
    const page = pageFrom(params);
    const { universes, loading, error } = useUniverses((page - 1) * UNIVERSES_PAGE_SIZE);
    const { user } = useAuth();
    const list = universes?.universes ?? [];

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: "/browse", label: "Card catalogue" }]}
                title="Original universes"
                lede={
                    universes === null
                        ? "Worlds made here by writers on this site."
                        : `Worlds made here by writers on this site. ${counted(universes.total, "universe", "universes")} so far, most recently changed first.`
                }
                actions={
                    user !== null ? (
                        <ButtonLink to="/universes/new" variant="primary">
                            Start a universe
                        </ButtonLink>
                    ) : undefined
                }
            />
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The universes could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading…</p>}
            {universes !== null && list.length === 0 && (
                <p className={styles.empty}>No universes yet. Start the first one.</p>
            )}
            <UniverseShelf universes={list} showOwner />
            <Pagination
                label="Pages of universes"
                page={page}
                pageCount={Math.max(1, Math.ceil((universes?.total ?? 0) / UNIVERSES_PAGE_SIZE))}
                hrefFor={target => (target === 1 ? "/browse/universes" : `/browse/universes?page=${target}`)}
            />
        </div>
    );
}
