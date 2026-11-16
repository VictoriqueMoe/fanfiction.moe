import { useEffect, useLayoutEffect, useState } from "react";
import { useNavigate } from "react-router";
import type { PageSnapshot, TurnDirection } from "../../components/PageTurn/pageTurn";
import type { CommentTarget } from "../../domain/comments";
import type { ReaderSettings } from "../../domain/readerSettings";
import { chapterHref } from "../../domain/works";
import { useMarkRead, useRecordReading } from "../../hooks/mutations/works";
import { useChapter } from "../../hooks/queries/works";
import type { WorkDetail } from "../../types/api";

export type StoryReaderOptions = {
    work: WorkDetail;
    current: number;
    entire: boolean;
    settings: ReaderSettings;
    signedIn: boolean;
};

export type Handoff = {
    chapter: number;
    from: PageSnapshot;
    direction: TurnDirection;
};

export function useStoryReader({ work, current, entire, settings, signedIn }: StoryReaderOptions) {
    const navigate = useNavigate();
    const { mutate: recordReading } = useRecordReading();
    const markRead = useMarkRead();
    const view = `${current}|${entire}|${settings.layout}`;
    const [shownView, setShownView] = useState(view);
    const [leaving, setLeaving] = useState<Handoff | null>(null);
    const [entrance, setEntrance] = useState<Handoff | null>(null);
    const chapter = work.chapters.find(candidate => candidate.chapter_number === current);
    const previous = work.chapters.find(candidate => candidate.chapter_number === current - 1);
    const next = work.chapters.find(candidate => candidate.chapter_number === current + 1);
    useChapter(work.id, previous?.chapter_number ?? 0);
    useChapter(work.id, next?.chapter_number ?? 0);
    const opened = useChapter(work.id, entire || chapter === undefined ? 0 : current).chapter !== null;
    const reading = signedIn && !entire && chapter !== undefined;
    const shown = entire ? work.chapters : work.chapters.filter(candidate => candidate.chapter_number === current);
    const pagedChapter = settings.layout === "pages" && !entire ? chapter : undefined;
    const total = Math.max(work.chapter_count, current);
    const commentTarget: CommentTarget =
        entire || chapter === undefined
            ? { kind: "story", workId: work.id }
            : { kind: "chapter", workId: work.id, chapterId: chapter.id };
    const commentCount =
        entire || chapter === undefined
            ? work.comment_count - work.chapters.reduce((sum, item) => sum + item.comment_count, 0)
            : chapter.comment_count;

    if (view !== shownView) {
        setShownView(view);
        setEntrance(leaving !== null && leaving.chapter === current ? leaving : null);
        setLeaving(null);
    }

    useLayoutEffect(() => {
        window.scrollTo(0, 0);
    }, [current, entire]);

    useEffect(() => {
        if (!reading) {
            return;
        }

        recordReading({ workId: work.id, chapterNumber: current });
    }, [reading, recordReading, work.id, current]);

    return {
        onReachEnd:
            reading && opened && current > work.read_through && !markRead.isPending
                ? () => {
                      markRead.mutate({ workId: work.id, chapterNumber: current });
                  }
                : undefined,
        chapter,
        previous,
        next,
        shown,
        pagedChapter,
        total,
        commentTarget,
        commentCount,
        entrance,
        setLeaving,
        onBeforeFirst:
            previous === undefined
                ? undefined
                : (from: PageSnapshot) => {
                      setLeaving({ chapter: previous.chapter_number, from, direction: "back" });
                      navigate(chapterHref(work.id, previous.chapter_number));
                  },
        onAfterLast:
            next === undefined
                ? undefined
                : (from: PageSnapshot) => {
                      setLeaving({ chapter: next.chapter_number, from, direction: "forward" });
                      navigate(chapterHref(work.id, next.chapter_number));
                  },
    };
}
