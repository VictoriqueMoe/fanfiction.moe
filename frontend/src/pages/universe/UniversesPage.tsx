import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { UniverseShelf } from "../../components/library/UniverseShelf/UniverseShelf";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { counted } from "../../domain/works";
import { useUniverses } from "../../hooks/queries/universes";
import { useAuth } from "../../hooks/useAuth";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useTableView } from "../../hooks/useTableView";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./UniversesPage.module.css";

export function UniversesPage() {
    usePageTitle("Original universes");
    const table = usePagedList();
    const view = useTableView("universes");
    const { universes, loading, error } = useUniverses(table.query);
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
            <PaginatedTable
                label="Universes"
                table={table}
                total={universes?.total ?? null}
                view={view}
                searchLabel="Search universes"
                empty="No universes yet. Start the first one."
            >
                <UniverseShelf universes={list} showOwner view={view.mode} />
            </PaginatedTable>
        </div>
    );
}
