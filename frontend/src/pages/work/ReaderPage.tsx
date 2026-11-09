import { Navigate, useParams, useSearchParams } from "react-router";
import { chapterHref } from "../../domain/works";
import { useAuth } from "../../hooks/useAuth";
import { useReaderSettings } from "../../hooks/useReaderSettings";
import type { WorkDetail } from "../../types/api";
import { StoryGate } from "./StoryGate";
import { StoryReader } from "./StoryReader";

type ReaderProps = {
    work: WorkDetail;
};

function Reader({ work }: ReaderProps) {
    const { chapterNumber } = useParams();
    const [searchParams] = useSearchParams();
    const { user } = useAuth();
    const { settings, update } = useReaderSettings();
    const current = Number(chapterNumber ?? "1");
    const isAuthor = user !== null && user.id === work.author.id;

    if (work.chapters.length > 0 && !work.chapters.some(chapter => chapter.chapter_number === current)) {
        return <Navigate to={chapterHref(work.id, 1)} replace />;
    }

    return (
        <StoryReader
            work={work}
            current={current}
            entire={searchParams.get("view") === "entire"}
            isAuthor={isAuthor}
            canEdit={work.can_edit}
            signedIn={user !== null}
            settings={settings}
            update={update}
        />
    );
}

export function ReaderPage() {
    const { workId = "" } = useParams();

    return <StoryGate workId={workId}>{work => <Reader work={work} />}</StoryGate>;
}
