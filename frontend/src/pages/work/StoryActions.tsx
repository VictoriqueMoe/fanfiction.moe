import { useState } from "react";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { chapterHref, entireStoryHref } from "../../domain/works";
import { useStoryDownloads } from "../../hooks/queries/downloads";
import { useAuth } from "../../hooks/useAuth";
import { useIsMobile } from "../../hooks/useIsMobile";
import type { WorkDetail } from "../../types/api";
import { AuthorTools } from "./AuthorTools";
import { SeriesPicker } from "./SeriesPicker";
import { ShelfActions } from "./ShelfActions";
import styles from "./StoryActions.module.css";
import { StoryRemoval } from "./StoryRemoval";

export type StoryActionsProps = {
    work: WorkDetail;
    viewerId: string | null;
};

export function StoryActions({ work, viewerId }: StoryActionsProps) {
    const [picking, setPicking] = useState(false);
    const isMobile = useIsMobile();
    const progress = work.reading_progress;
    const hasChapters = work.chapters.length > 0;
    const isAuthor = viewerId === work.author.id;
    const downloads = useStoryDownloads(work.id);
    const { permissions } = useAuth();
    const shelved = viewerId !== null && !isAuthor && !work.viewer_blocked;
    const toolSize = isMobile ? "medium" : "small";

    return (
        <>
            <div className={isMobile ? styles.reading : styles.inline}>
                {hasChapters && (
                    <ButtonLink to={chapterHref(work.id, Math.max(1, progress))} variant="primary">
                        {progress > 1 ? `Carry on from chapter ${progress}` : "Start reading"}
                    </ButtonLink>
                )}
                {progress > 1 && <ButtonLink to={chapterHref(work.id, 1)}>Start from chapter 1</ButtonLink>}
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
                    {isAuthor && (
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
            {picking && (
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
