import { useState } from "react";
import { useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { BookmarkDialog } from "../../components/BookmarkDialog/BookmarkDialog";
import { Button } from "../../components/Button/Button";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { Pagination } from "../../components/Pagination/Pagination";
import { pageFrom } from "../../domain/filters";
import { BOOKMARKS_PAGE_SIZE, useBookmarks } from "../../hooks/queries/shelf";
import { useAuth } from "../../hooks/useAuth";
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
    const { user } = useAuth();
    const [params] = useSearchParams();
    const page = pageFrom(params);
    const { bookmarks, loading, error } = useBookmarks(user?.username ?? "", (page - 1) * BOOKMARKS_PAGE_SIZE);
    const [editing, setEditing] = useState<BookmarkItem | null>(null);
    const [now] = useState(() => new Date());
    const items = bookmarks?.bookmarks ?? [];

    return (
        <section aria-label="Bookmarks" className={styles.section}>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "Your bookmarks could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading bookmarks…</p>}
            {bookmarks !== null && items.length === 0 && (
                <p className={styles.muted}>Nothing kept yet. Bookmark a story from its page to keep it here.</p>
            )}
            {items.length > 0 && (
                <ol className={styles.bookmarks}>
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
                                {item.bookmark.notes !== "" && <p dir="auto">{item.bookmark.notes}</p>}
                            </div>
                        </li>
                    ))}
                </ol>
            )}
            <Pagination
                label="Pages of bookmarks"
                page={page}
                pageCount={Math.max(1, Math.ceil((bookmarks?.total ?? 0) / BOOKMARKS_PAGE_SIZE))}
                hrefFor={target => (target === 1 ? "/shelf" : `/shelf?page=${target}`)}
            />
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
