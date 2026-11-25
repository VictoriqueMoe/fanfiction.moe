import { Navigate, useParams, useSearchParams } from "react-router";
import { chapterHref } from "../../domain/works";
import { useAuth } from "../../hooks/useAuth";
import { useIsMobile } from "../../hooks/useIsMobile";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useReaderSettings } from "../../hooks/useReaderSettings";
import type { WorkDetail } from "../../types/api";
import { MobileReader } from "./MobileReader";
import { StoryGate } from "./StoryGate";
import { StoryReader } from "./StoryReader";

type ReaderProps = {
    work: WorkDetail;
};

function Reader({ work }: ReaderProps) {
    const { chapterNumber } = useParams();
    const [searchParams] = useSearchParams();
    const { user } = useAuth();
    const isMobile = useIsMobile();
    const { settings, update } = useReaderSettings();
    const current = Number(chapterNumber ?? "1");
    const isAuthor = user !== null && user.id === work.author?.id;
    const entire = searchParams.get("view") === "entire";
    const chapter = work.chapters.find(candidate => candidate.chapter_number === current);
    const chapterName = chapter === undefined || chapter.title === "" ? `Chapter ${current}` : chapter.title;
    usePageTitle(entire || work.chapters.length < 2 ? work.title : `${work.title}: ${chapterName}`);

    if (work.chapters.length > 0 && !work.chapters.some(chapter => chapter.chapter_number === current)) {
        return <Navigate to={chapterHref(work.id, 1)} replace />;
    }

    const View = isMobile ? MobileReader : StoryReader;

    return (
        <View
            work={work}
            current={current}
            entire={entire}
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
