import { useId, useRef, useState } from "react";
import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryPicker } from "../../components/CategoryPicker/CategoryPicker";
import { Choice, ChoiceGroup } from "../../components/Choice/Choice";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { UniverseChooser } from "../../components/UniverseChooser/UniverseChooser";
import { UploadProgressBar } from "../../components/UploadProgressBar/UploadProgressBar";
import { isNewFandom, NEW_UNIVERSE_ID, type PickedCategory, toNewFandoms, type WorkKind } from "../../domain/posting";
import { uploadPercent } from "../../domain/uploadProgress";
import { counted } from "../../domain/works";
import { useImportStories } from "../../hooks/mutations/import";
import { useBrowse, useMyUniverses } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./ImportPage.module.css";

const ACCEPTED = ".docx,.odt,.txt,.md,.markdown,.html,.htm,.epub,.zip";

const FORMATS: readonly { name: string; detail: string }[] = [
    {
        name: "Word (.docx) and OpenDocument (.odt)",
        detail: "Headings start new chapters; the title comes from the document or its first heading.",
    },
    { name: "Plain text and Markdown", detail: "Paragraphs are kept; Markdown headings start new chapters." },
    {
        name: "An AO3 download, HTML or EPUB",
        detail: "Title, summary, rating, warnings, fandoms, characters, relationships, tags and chapters.",
    },
    { name: "Any other EPUB", detail: "Title, description and each chapter of the book." },
    { name: "A backup from this site", detail: "Your stories, chapters and covers come back as drafts." },
];

function categoryIdsFor(kind: WorkKind, fandoms: readonly PickedCategory[], universe: PickedCategory | null): string[] {
    if (kind === "fan") {
        return fandoms.filter(fandom => !isNewFandom(fandom)).map(fandom => fandom.id);
    }

    if (kind === "original" && universe !== null && universe.id !== NEW_UNIVERSE_ID) {
        return [universe.id];
    }

    return [];
}

export function ImportPage() {
    usePageTitle("Import stories");
    const [file, setFile] = useState<File | null>(null);
    const [kind, setKind] = useState<WorkKind>("fan");
    const [fandoms, setFandoms] = useState<PickedCategory[]>([]);
    const [universe, setUniverse] = useState<PickedCategory | null>(null);
    const [percent, setPercent] = useState(0);
    const fileInput = useRef<HTMLInputElement>(null);
    const fileInputId = useId();
    const { user } = useAuth();
    const { browse } = useBrowse();
    const { universes } = useMyUniverses(user !== null);
    const upload = useImportStories();
    const result = upload.data;
    const startingUniverse = kind === "original" && universe?.id === NEW_UNIVERSE_ID;
    const universeMissing = kind === "original" && universe === null;

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: "/stories/new", label: "Post a story" }]}
                title="Import stories"
                lede="Bring in stories you wrote elsewhere. Each one arrives as a draft for you to check before you post it."
            />

            <div className={styles.desk}>
                <PaperSheet labelledBy="import-form-title">
                    <h2 id="import-form-title" className={styles.sheetTitle}>
                        The file
                    </h2>
                    <form
                        className={styles.form}
                        onSubmit={event => {
                            event.preventDefault();
                            if (file !== null) {
                                setPercent(0);
                                upload.mutate({
                                    file,
                                    categoryIds: categoryIdsFor(kind, fandoms, universe),
                                    newFandoms: kind === "fan" ? toNewFandoms(fandoms.filter(isNewFandom)) : [],
                                    newUniverse: startingUniverse ? { name: universe.name.trim() } : null,
                                    noFandom: kind === "none",
                                    onProgress: (sent, total) => {
                                        setPercent(uploadPercent(sent, total));
                                    },
                                });
                            }
                        }}
                    >
                        <div className={styles.picker}>
                            <Button
                                aria-controls={fileInputId}
                                onClick={() => {
                                    fileInput.current?.click();
                                }}
                            >
                                {file === null ? "Choose a file" : "Choose another file"}
                            </Button>
                            <span className={styles.fileName} dir="auto">
                                {file === null ? "No file chosen yet" : file.name}
                            </span>
                            <input
                                ref={fileInput}
                                id={fileInputId}
                                type="file"
                                accept={ACCEPTED}
                                hidden
                                onChange={event => {
                                    setFile(event.target.files?.[0] ?? null);
                                    upload.reset();
                                    event.target.value = "";
                                }}
                            />
                        </div>
                        <fieldset className={styles.form}>
                            <legend className={styles.legend}>Where they belong</legend>
                            <p className={styles.hint}>
                                AO3 downloads and backups say which fandom or universe they belong to. For any other
                                file, choose here. A fandom an AO3 download names that this site does not list is left
                                out, and a note says so.
                            </p>
                            <ChoiceGroup legend="What are you importing?">
                                <Choice
                                    type="radio"
                                    name="import-kind"
                                    value="fan"
                                    label="Fanfiction"
                                    hint="Based on a book, show, game or other story, including universes other writers made here."
                                    checked={kind === "fan"}
                                    onChange={() => {
                                        setKind("fan");
                                    }}
                                />
                                <Choice
                                    type="radio"
                                    name="import-kind"
                                    value="original"
                                    label="An original story"
                                    hint="Set in a world of your own. Pick one of your universes or start a new one."
                                    checked={kind === "original"}
                                    onChange={() => {
                                        setKind("original");
                                    }}
                                />
                                <Choice
                                    type="radio"
                                    name="import-kind"
                                    value="none"
                                    label="No fandom"
                                    hint="Original fiction, poetry or other writing not set in any fandom or universe. They are listed under No fandom."
                                    checked={kind === "none"}
                                    onChange={() => {
                                        setKind("none");
                                    }}
                                />
                            </ChoiceGroup>
                            {kind === "fan" && (
                                <CategoryPicker
                                    value={fandoms}
                                    onChange={setFandoms}
                                    mediaTypes={browse?.media_types ?? []}
                                />
                            )}
                            {kind === "original" && (
                                <UniverseChooser
                                    universes={universes}
                                    value={universe}
                                    onChange={setUniverse}
                                    currentUser={user?.username ?? ""}
                                />
                            )}
                        </fieldset>
                        {upload.error !== null && (
                            <Banner tone="danger">
                                {errorMessage(upload.error, "The file could not be imported.")}
                            </Banner>
                        )}
                        <div className={styles.actions}>
                            <Button
                                type="submit"
                                variant="primary"
                                disabled={file === null || upload.isPending || universeMissing}
                            >
                                {upload.isPending ? "Importing…" : "Import"}
                            </Button>
                        </div>
                        {upload.isPending && <UploadProgressBar percent={percent} />}
                    </form>
                </PaperSheet>

                <TapedNote tone="mint" className={styles.formats}>
                    <h2 className={styles.sheetTitle}>What it reads</h2>
                    <ul className={styles.formatList}>
                        {FORMATS.map(format => (
                            <li key={format.name}>
                                <strong>{format.name}</strong>
                                <span>{format.detail}</span>
                            </li>
                        ))}
                    </ul>
                </TapedNote>
            </div>

            {result !== undefined && (
                <section aria-labelledby="import-result-title" className={styles.results}>
                    <h2 id="import-result-title" className={styles.sheetTitle}>
                        {result.stories.length > 0
                            ? `${counted(result.stories.length, "draft", "drafts")} ready to check`
                            : "Nothing was imported"}
                    </h2>
                    {result.stories.length > 0 && (
                        <ul className={styles.drafts}>
                            {result.stories.map(story => (
                                <li key={story.id} className={styles.draft}>
                                    <Link to={`/stories/${story.id}`} className={styles.draftTitle} dir="auto">
                                        {story.title}
                                    </Link>
                                    <span className={styles.hint}>
                                        {counted(story.chapters, "chapter", "chapters")}, saved as a draft
                                    </span>
                                    {story.notes.length > 0 && (
                                        <ul className={styles.notes}>
                                            {story.notes.map(note => (
                                                <li key={note} dir="auto">
                                                    {note}
                                                </li>
                                            ))}
                                        </ul>
                                    )}
                                    <ButtonLink to={`/stories/${story.id}/edit`} size="small">
                                        Check and post
                                    </ButtonLink>
                                </li>
                            ))}
                        </ul>
                    )}
                    {result.failed.length > 0 && (
                        <Banner tone="warning">
                            <ul className={styles.notes}>
                                {result.failed.map(failure => (
                                    <li key={failure.title} dir="auto">
                                        {failure.title}: {failure.reason}
                                    </li>
                                ))}
                            </ul>
                        </Banner>
                    )}
                </section>
            )}
        </div>
    );
}
