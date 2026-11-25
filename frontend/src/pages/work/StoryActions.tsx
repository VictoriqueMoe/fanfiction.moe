import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { chapterHref, chapterToRead, entireStoryHref, finishedReading, readingOf } from "../../domain/works";
import { useForgetReading, useMarkRead } from "../../hooks/mutations/works";
import { useStoryDownloads } from "../../hooks/queries/downloads";
import { useAuth } from "../../hooks/useAuth";
import { useIsMobile } from "../../hooks/useIsMobile";
import type { WorkDetail } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { AuthorTools } from "./AuthorTools";
import { SeriesPicker } from "./SeriesPicker";
import { ShelfActions } from "./ShelfActions";
import styles from "./StoryActions.module.css";
import { StoryRemoval } from "./StoryRemoval";

export type StoryActionsProps = {
    work: WorkDetail;
    viewerId: string | null;
};

function readLabel(finished: boolean, next: number): string {
    if (finished) {
        return "Read again from chapter 1";
    }

    return next > 1 ? `Carry on from chapter ${next}` : "Start reading";
}

export function StoryActions({ work, viewerId }: StoryActionsProps) {
    const [picking, setPicking] = useState(false);
    const isMobile = useIsMobile();
    const markRead = useMarkRead();
    const forgetReading = useForgetReading();
    const reading = readingOf(work);
    const chapterCount = work.chapters.length;
    const finished = finishedReading(reading, chapterCount);
    const next = finished ? 1 : chapterToRead(reading, chapterCount);
    const hasChapters = chapterCount > 0;
    const isAuthor = viewerId === work.author?.id;
    const downloads = useStoryDownloads(work.id);
    const { permissions } = useAuth();
    const shelved = viewerId !== null && !isAuthor && !work.viewer_blocked;
    const toolSize = isMobile ? "medium" : "small";

    return (
        <>
            <div className={isMobile ? styles.reading : styles.inline}>
                {hasChapters && (
                    <ButtonLink to={chapterHref(work.id, next)} variant="primary">
                        {readLabel(finished, next)}
                    </ButtonLink>
                )}
                {next > 1 && <ButtonLink to={chapterHref(work.id, 1)}>Start from chapter 1</ButtonLink>}
                {viewerId !== null && hasChapters && !finished && (
                    <Button
                        disabled={markRead.isPending}
                        onClick={() => {
                            markRead.mutate({ workId: work.id, chapterNumber: chapterCount });
                        }}
                    >
                        Mark as read
                    </Button>
                )}
                {viewerId !== null && reading.read_through > 0 && (
                    <Button
                        disabled={forgetReading.isPending}
                        onClick={() => {
                            forgetReading.mutate(work.id);
                        }}
                    >
                        Mark as unread
                    </Button>
                )}
                {work.chapters.length > 1 && (
                    <ButtonLink to={entireStoryHref(work.id)}>Read it all on one page</ButtonLink>
                )}
                {work.allow_download &&
                    work.status !== "draft" &&
                    downloads.map(download => (
                        <ButtonLink key={download.format} to={download.href} reloadDocument size={toolSize}>
                            Download {download.label}
                        </ButtonLink>
                    ))}
            </div>
            {markRead.error !== null && (
                <Banner tone="danger">{errorMessage(markRead.error, "The story could not be marked as read.")}</Banner>
            )}
            {forgetReading.error !== null && (
                <Banner tone="danger">
                    {errorMessage(forgetReading.error, "The story could not be marked as unread.")}
                </Banner>
            )}
            {shelved && (
                <div className={isMobile ? styles.grid : styles.inline}>
                    <ShelfActions work={work} />
                </div>
            )}
            {(work.can_edit || isAuthor) && (
                <div className={isMobile ? styles.grid : styles.inline}>
                    {work.can_edit && (
                        <AuthorTools workId={work.id} canAddChapter={work.can_add_chapter} size={toolSize} />
                    )}
                    {isAuthor && !work.anonymous && (
                        <Button
                            size={toolSize}
                            onClick={() => {
                                setPicking(true);
                            }}
                        >
                            Add to a series
                        </Button>
                    )}
                </div>
            )}
            <div className={isMobile ? styles.quiet : styles.inline}>
                {isAuthor && <StoryRemoval work={work} asStaff={false} />}
                {viewerId !== null && !isAuthor && (
                    <ReportButton target={{ type: "fanfic", id: work.id }} what="story" />
                )}
                {!isAuthor && permissions.includes("delete_any_fanfic") && <StoryRemoval work={work} asStaff />}
            </div>
            {picking && work.author !== undefined && (
                <SeriesPicker
                    workId={work.id}
                    authorUsername={work.author.username}
                    onClose={() => {
                        setPicking(false);
                    }}
                />
            )}
        </>
    );
}
