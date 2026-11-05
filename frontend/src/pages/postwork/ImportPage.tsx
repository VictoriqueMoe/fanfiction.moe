import { useId, useRef, useState } from "react";
import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { CategoryPicker } from "../../components/CategoryPicker/CategoryPicker";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import type { PickedCategory } from "../../domain/posting";
import { counted } from "../../domain/works";
import { useImportStories } from "../../hooks/mutations/import";
import { useBrowse } from "../../hooks/queries/works";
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
        detail: "Title, summary, rating, warnings, fandoms, characters, pairings, tags and chapters.",
    },
    { name: "Any other EPUB", detail: "Title, description and each chapter of the book." },
    { name: "A backup from this site", detail: "Your stories, chapters and covers come back as drafts." },
];

export function ImportPage() {
    const [file, setFile] = useState<File | null>(null);
    const [homes, setHomes] = useState<PickedCategory[]>([]);
    const fileInput = useRef<HTMLInputElement>(null);
    const fileInputId = useId();
    const { browse } = useBrowse();
    const upload = useImportStories();
    const result = upload.data;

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
                                upload.mutate({ file, categoryIds: homes.map(home => home.id) });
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
                                file, pick the fandom or universe here.
                            </p>
                            <CategoryPicker value={homes} onChange={setHomes} mediaTypes={browse?.media_types ?? []} />
                        </fieldset>
                        {upload.error !== null && (
                            <Banner tone="danger">
                                {errorMessage(upload.error, "The file could not be imported.")}
                            </Banner>
                        )}
                        <div className={styles.actions}>
                            <Button type="submit" variant="primary" disabled={file === null || upload.isPending}>
                                {upload.isPending ? "Importing…" : "Import"}
                            </Button>
                        </div>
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
