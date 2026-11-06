import { ButtonLink } from "../../components/Button/ButtonLink";
import { chapterHref } from "../../domain/works";

export type AuthorToolsProps = {
    workId: string;
    canAddChapter: boolean;
    chapter?: number;
};

export function AuthorTools({ workId, canAddChapter, chapter }: AuthorToolsProps) {
    return (
        <>
            <ButtonLink to={`/stories/${workId}/edit`} size="small">
                Edit story
            </ButtonLink>
            {chapter !== undefined && (
                <ButtonLink to={`${chapterHref(workId, chapter)}/edit`} size="small">
                    Edit chapter
                </ButtonLink>
            )}
            {canAddChapter && (
                <ButtonLink to={`/stories/${workId}/chapters/new`} size="small">
                    Add a chapter
                </ButtonLink>
            )}
        </>
    );
}
