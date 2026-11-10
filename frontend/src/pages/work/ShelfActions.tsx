import { useState } from "react";
import { BookmarkDialog } from "../../components/BookmarkDialog/BookmarkDialog";
import { Button } from "../../components/Button/Button";
import { countFormat } from "../../domain/works";
import { useGiveKudos, useSubscribe, useTakeBackKudos, useUnsubscribe } from "../../hooks/mutations/shelf";
import type { WorkDetail } from "../../types/api";

export type ShelfActionsProps = {
    work: WorkDetail;
};

export function ShelfActions({ work }: ShelfActionsProps) {
    const [bookmarking, setBookmarking] = useState(false);
    const give = useGiveKudos();
    const takeBack = useTakeBackKudos();
    const subscribe = useSubscribe();
    const unsubscribe = useUnsubscribe();
    const target = { kind: "fanfic" as const, id: work.id };
    const bookmark = work.viewer_bookmark ?? null;

    return (
        <>
            {work.allow_kudos && (
                <Button
                    aria-pressed={work.viewer_kudos}
                    disabled={give.isPending || takeBack.isPending}
                    onClick={() => {
                        if (work.viewer_kudos) {
                            takeBack.mutate(work.id);
                            return;
                        }

                        give.mutate(work.id);
                    }}
                >
                    {work.viewer_kudos ? "Kudos left" : "Leave kudos"} ({countFormat.format(work.kudos_count)})
                </Button>
            )}
            <Button
                aria-pressed={bookmark !== null}
                onClick={() => {
                    setBookmarking(true);
                }}
            >
                {bookmark === null ? "Bookmark" : "Bookmarked"}
            </Button>
            <Button
                aria-pressed={work.viewer_subscribed}
                disabled={subscribe.isPending || unsubscribe.isPending}
                onClick={() => {
                    if (work.viewer_subscribed) {
                        unsubscribe.mutate(target);
                        return;
                    }

                    subscribe.mutate(target);
                }}
            >
                {work.viewer_subscribed ? "Following" : "Follow new chapters"}
            </Button>
            {bookmarking && (
                <BookmarkDialog
                    workId={work.id}
                    title={work.title}
                    existing={bookmark}
                    onClose={() => {
                        setBookmarking(false);
                    }}
                />
            )}
        </>
    );
}
