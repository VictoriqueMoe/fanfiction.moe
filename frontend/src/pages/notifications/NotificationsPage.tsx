import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { NoteList } from "../../components/library/NoteList/NoteList";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { Pagination } from "../../components/Pagination/Pagination";
import { ToggleGroup } from "../../components/ToggleGroup/ToggleGroup";
import { pageFrom } from "../../domain/filters";
import { counted } from "../../domain/works";
import { useMarkAllNotificationsRead } from "../../hooks/mutations/notifications";
import { NOTIFICATIONS_PAGE_SIZE, useNotifications, useUnreadCount } from "../../hooks/queries/notifications";
import type { NotificationShow } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./NotificationsPage.module.css";

function showFrom(raw: string | null): NotificationShow {
    return raw === "all" ? "all" : "unread";
}

export function NotificationsPage() {
    const [params, setParams] = useSearchParams();
    const show = showFrom(params.get("show"));
    const page = pageFrom(params);
    const { list, loading, error } = useNotifications(show, (page - 1) * NOTIFICATIONS_PAGE_SIZE, true);
    const { count } = useUnreadCount(true);
    const markAll = useMarkAllNotificationsRead();
    const notifications = list?.notifications ?? [];
    const pageCount = Math.max(1, Math.ceil((list?.total ?? 0) / NOTIFICATIONS_PAGE_SIZE));
    const [now] = useState(() => new Date());

    return (
        <div className={styles.page}>
            <PageTitle
                title="Notes for you"
                lede={count === 0 ? "You have read every note." : `${counted(count, "new note", "new notes")}.`}
                actions={
                    <Button disabled={count === 0 || markAll.isPending} onClick={() => markAll.mutate()}>
                        Mark all as read
                    </Button>
                }
            />

            <PaperSheet label="Your notes">
                <ToggleGroup
                    label="Which notes"
                    value={show}
                    options={[
                        { value: "unread", label: count === 0 ? "Unread" : `Unread (${count})` },
                        { value: "all", label: "All" },
                    ]}
                    onChange={next => {
                        setParams(next === "unread" ? {} : { show: next });
                    }}
                />

                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "Notifications could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}
                {!loading && error === null && notifications.length === 0 && (
                    <p className={styles.empty}>
                        {show === "unread" ? (
                            <>
                                Nothing new. <Link to="/notifications?show=all">See every note</Link>
                            </>
                        ) : (
                            "Nothing here yet. Comments, replies and mentions will show up here."
                        )}
                    </p>
                )}

                {notifications.length > 0 && <NoteList notifications={notifications} now={now} />}

                <Pagination
                    label="Notification pages"
                    page={page}
                    pageCount={pageCount}
                    hrefFor={target => {
                        const next = new URLSearchParams(params);
                        next.set("page", String(target));
                        return `/notifications?${next.toString()}`;
                    }}
                />
            </PaperSheet>
        </div>
    );
}
