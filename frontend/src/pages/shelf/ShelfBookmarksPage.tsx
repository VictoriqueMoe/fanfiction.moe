import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { BookmarkDialog } from "../../components/BookmarkDialog/BookmarkDialog";
import { Button } from "../../components/Button/Button";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { ViewList } from "../../components/library/ViewList/ViewList";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { useBookmarks } from "../../hooks/queries/shelf";
import { useAuth } from "../../hooks/useAuth";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useTableView } from "../../hooks/useTableView";
import type { BookmarkItem } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Shelf.module.css";

function reachLabel(item: BookmarkItem): string {
    if (item.bookmark.is_rec) {
        return "Recommended to everyone";
    }

    return item.bookmark.is_private ? "Only you" : "Everyone";
}

export function ShelfBookmarksPage() {
    usePageTitle("Your shelf: Bookmarks");
    const { user } = useAuth();
    const table = usePagedList();
    const view = useTableView();
    const { bookmarks, loading, error } = useBookmarks(user?.username ?? "", table.query);
    const [editing, setEditing] = useState<BookmarkItem | null>(null);
    const [now] = useState(() => new Date());
    const items = bookmarks?.bookmarks ?? [];

    return (
        <section aria-label="Bookmarks" className={styles.section}>
            {error !== null && (
                <ReadLimitNotice error={error}>
                    <Banner tone="danger">{errorMessage(error, "Your bookmarks could not be loaded.")}</Banner>
                </ReadLimitNotice>
            )}
            {loading && <p role="status">Loading bookmarks…</p>}
            <PaginatedTable
                label="Bookmarks"
                table={table}
                total={bookmarks?.total ?? null}
                hidden={bookmarks?.hidden_count}
                view={view}
                searchLabel="Search your bookmarks"
                empty="Nothing kept yet. Bookmark a story from its page to keep it here."
            >
                <ViewList view={view.mode} cardsClassName={styles.bookmarks}>
                    {items.map(item => (
                        <li key={item.fanfic.id} className={styles.bookmark}>
                            <IndexCard work={item.fanfic} now={now} />
                            <div className={styles.slip}>
                                <div className={styles.slipHead}>
                                    <span className={styles.reach}>{reachLabel(item)}</span>
                                    <Button
                                        size="small"
                                        variant="ghost"
                                        onClick={() => {
                                            setEditing(item);
                                        }}
                                    >
                                        Edit
                                    </Button>
                                </div>
                                {item.bookmark.notes !== "" && <SimpleText html={item.bookmark.notes} />}
                            </div>
                        </li>
                    ))}
                </ViewList>
            </PaginatedTable>
            {editing !== null && (
                <BookmarkDialog
                    workId={editing.fanfic.id}
                    title={editing.fanfic.title}
                    existing={editing.bookmark}
                    onClose={() => {
                        setEditing(null);
                    }}
                />
            )}
        </section>
    );
}
