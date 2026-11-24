import { useState } from "react";
import { Link } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { MobileBookSpread } from "../../components/BookSpread/MobileBookSpread";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { buttonClassName } from "../../components/Button/buttonClassName";
import { ChapterNav } from "../../components/ChapterNav/ChapterNav";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { ContentsList } from "../../components/library/ContentsList/ContentsList";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { ReaderSettingsPanel } from "../../components/ReaderSettingsPanel/ReaderSettingsPanel";
import { ReaderText } from "../../components/ReaderText/ReaderText";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { Sheet } from "../../components/Sheet/Sheet";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { commentScope } from "../../domain/comments";
import {
    authorName,
    chapterLabel,
    chapterTitle,
    countFormat,
    readingOf,
    storyHref,
    timeLeftInChapter,
} from "../../domain/works";
import { AuthorTools } from "./AuthorTools";
import { ChapterText } from "./ChapterText";
import styles from "./MobileReader.module.css";
import { ReadingWave } from "./ReadingWave";
import type { StoryReaderProps } from "./StoryReader";
import { useStoryReader } from "./useStoryReader";

type Menu = "closed" | "menu" | "contents" | "text" | "note";

const MENU_TITLES: Record<Exclude<Menu, "closed">, string> = {
    menu: "Reading menu",
    contents: "Contents",
    text: "How it reads",
    note: "Author’s note",
};

export function MobileReader({
    work,
    current,
    entire,
    isAuthor,
    canEdit,
    signedIn,
    settings,
    update,
}: StoryReaderProps) {
    const [menu, setMenu] = useState<Menu>("closed");
    const [menuChapter, setMenuChapter] = useState(current);
    const {
        chapter,
        shown,
        pagedChapter,
        total,
        commentTarget,
        commentCount,
        entrance,
        onBeforeFirst,
        onAfterLast,
        onReachEnd,
    } = useStoryReader({ work, current, entire, settings, signedIn });

    if (menuChapter !== current) {
        setMenuChapter(current);
        setMenu("closed");
    }

    const close = () => {
        setMenu("closed");
    };

    return (
        <div className={styles.reader}>
            <div className={pagedChapter === undefined ? styles.flow : styles.frame}>
                <header className={styles.bar}>
                    <ButtonLink
                        to={storyHref(work.id)}
                        size="small"
                        variant="ghost"
                        className={styles.leave}
                        aria-label="Back to the story"
                    >
                        <svg aria-hidden="true" viewBox="0 0 14 14">
                            <path d="M9 2L4 7l5 5" />
                        </svg>
                    </ButtonLink>
                    <div className={styles.heading}>
                        <Link to={storyHref(work.id)} className={styles.story} dir="auto">
                            {work.title}
                        </Link>
                        <span className={styles.chapter} dir="auto">
                            {entire ? "The whole story" : chapter !== undefined && chapterLabel(chapter)}
                        </span>
                    </div>
                    <Button
                        size="small"
                        aria-expanded={menu !== "closed"}
                        onClick={() => {
                            setMenu("menu");
                        }}
                    >
                        Menu
                    </Button>
                </header>

                {work.status === "draft" && (
                    <Banner tone="info">This story is a draft. Only you can see it until you publish it.</Banner>
                )}

                {pagedChapter !== undefined ? (
                    <div className={styles.pages}>
                        <MobileBookSpread
                            key={current}
                            entrance={entrance ?? undefined}
                            onBeforeFirst={onBeforeFirst}
                            onAfterLast={onAfterLast}
                            onReachEnd={onReachEnd}
                            footer={(place, pageJump) => (
                                <div className={styles.footer}>
                                    <ReadingWave current={current} total={total} fraction={place.fraction} />
                                    <div className={styles.where}>
                                        {pageJump}
                                        <span>{timeLeftInChapter(pagedChapter.word_count, place.fraction)}</span>
                                    </div>
                                </div>
                            )}
                        >
                            <ReaderText settings={settings}>
                                <h1 className={styles.title} dir="auto">
                                    {chapterTitle(pagedChapter)}
                                </h1>
                                <ChapterText workId={work.id} chapter={pagedChapter} titled={false} />
                            </ReaderText>
                        </MobileBookSpread>
                    </div>
                ) : (
                    <>
                        <article
                            key={entire ? "entire" : current}
                            aria-labelledby="reader-title"
                            className={styles.page}
                        >
                            <ReaderText settings={settings}>
                                <h1 id="reader-title" className={styles.title} dir="auto">
                                    {entire || chapter === undefined ? work.title : chapterTitle(chapter)}
                                </h1>
                                {shown.length === 0 && <p>This story has no chapters yet.</p>}
                                {shown.map(item => (
                                    <ChapterText
                                        key={item.id}
                                        workId={work.id}
                                        chapter={item}
                                        titled={entire}
                                        onEnd={onReachEnd}
                                    />
                                ))}
                            </ReaderText>
                        </article>
                        {!entire && (
                            <div className={styles.chapterNav}>
                                <ChapterNav workId={work.id} chapters={work.chapters} current={current} />
                            </div>
                        )}
                    </>
                )}
            </div>

            {work.status !== "draft" && (
                <div id="comments" className={styles.comments}>
                    <CommentsSection
                        key={commentScope(commentTarget)}
                        target={commentTarget}
                        blocked={work.viewer_blocked}
                    />
                </div>
            )}

            <Sheet
                isOpen={menu !== "closed"}
                onClose={close}
                title={menu === "closed" ? "" : MENU_TITLES[menu]}
                side="bottom"
            >
                {menu === "menu" ? (
                    <div className={styles.menu}>
                        <p className={styles.by}>
                            by <AuthorLink author={work.author} />
                        </p>
                        <Button
                            onClick={() => {
                                setMenu("contents");
                            }}
                        >
                            Contents
                        </Button>
                        <Button
                            onClick={() => {
                                setMenu("text");
                            }}
                        >
                            How it reads
                        </Button>
                        {work.notes !== "" && (
                            <Button
                                onClick={() => {
                                    setMenu("note");
                                }}
                            >
                                Author’s note
                            </Button>
                        )}
                        {!entire && (
                            <Button
                                onClick={() => {
                                    update({ layout: settings.layout === "pages" ? "scroll" : "pages" });
                                    close();
                                }}
                            >
                                {settings.layout === "pages" ? "Scroll instead" : "Turn pages instead"}
                            </Button>
                        )}
                        {work.status !== "draft" && (
                            <a href="#comments" className={buttonClassName("secondary", "medium")} onClick={close}>
                                Comments {countFormat.format(commentCount)}
                            </a>
                        )}
                        {canEdit && (
                            <AuthorTools
                                workId={work.id}
                                canAddChapter={work.can_add_chapter}
                                chapter={entire ? undefined : chapter?.chapter_number}
                            />
                        )}
                        {signedIn && !isAuthor && chapter !== undefined && !entire && (
                            <ReportButton target={{ type: "chapter", id: chapter.id }} what="chapter" />
                        )}
                    </div>
                ) : (
                    <div className={styles.panel}>
                        <Button
                            size="small"
                            variant="ghost"
                            className={styles.back}
                            onClick={() => {
                                setMenu("menu");
                            }}
                        >
                            ‹ Back
                        </Button>
                        {menu === "contents" && (
                            <nav aria-label="Contents">
                                <ContentsList
                                    compact
                                    workId={work.id}
                                    chapters={work.chapters}
                                    reading={readingOf(work)}
                                    current={entire ? undefined : current}
                                />
                            </nav>
                        )}
                        {menu === "text" && <ReaderSettingsPanel settings={settings} onChange={update} />}
                        {menu === "note" && (
                            <TapedNote tone="butter">
                                <h2 className={styles.noteTitle}>A note from {authorName(work.author)}</h2>
                                <SimpleText html={work.notes} />
                            </TapedNote>
                        )}
                    </div>
                )}
            </Sheet>
        </div>
    );
}
