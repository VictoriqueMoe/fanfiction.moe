import { ButtonLink } from "../../components/Button/ButtonLink";
import type { ButtonSize } from "../../components/Button/buttonClassName";
import { chapterHref } from "../../domain/works";

export type AuthorToolsProps = {
    workId: string;
    canAddChapter: boolean;
    chapter?: number;
    size?: ButtonSize;
};

export function AuthorTools({ workId, canAddChapter, chapter, size = "small" }: AuthorToolsProps) {
    return (
        <>
            <ButtonLink to={`/stories/${workId}/edit`} size={size}>
                Edit story info
            </ButtonLink>
            {chapter !== undefined && (
                <ButtonLink to={`${chapterHref(workId, chapter)}/edit`} size={size}>
                    Edit chapter
                </ButtonLink>
            )}
            {canAddChapter && (
                <ButtonLink to={`/stories/${workId}/chapters/new`} size={size}>
                    Add a chapter
                </ButtonLink>
            )}
        </>
    );
}
