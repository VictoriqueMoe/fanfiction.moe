import { ButtonLink } from "../../components/Button/ButtonLink";
import { chapterHref, entireStoryHref } from "../../domain/works";
import type { WorkDetail } from "../../types/api";
import { AuthorTools } from "./AuthorTools";

export type StoryActionsProps = {
    work: WorkDetail;
    isAuthor: boolean;
};

export function StoryActions({ work, isAuthor }: StoryActionsProps) {
    const progress = work.reading_progress;
    const hasChapters = work.chapters.length > 0;

    return (
        <>
            {hasChapters && (
                <ButtonLink to={chapterHref(work.id, Math.max(1, progress))} variant="primary">
                    {progress > 1 ? `Carry on from chapter ${progress}` : "Start reading"}
                </ButtonLink>
            )}
            {progress > 1 && <ButtonLink to={chapterHref(work.id, 1)}>Start from chapter 1</ButtonLink>}
            {work.chapters.length > 1 && <ButtonLink to={entireStoryHref(work.id)}>Read it all on one page</ButtonLink>}
            {isAuthor && <AuthorTools workId={work.id} />}
        </>
    );
}
